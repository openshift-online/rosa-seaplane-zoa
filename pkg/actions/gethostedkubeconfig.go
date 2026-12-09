package actions

import (
	"context"
	"fmt"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	hostedKubeconfigNamespacePrefix = "cluster-"
	hostedKubeconfigSecretSuffix    = "-admin-kubeconfig"
	hostedKubeconfigKey             = "kubeconfig"
)

func init() {
	Register(&getHostedKubeconfigAction{})
}

type getHostedKubeconfigAction struct{}

func (a *getHostedKubeconfigAction) Metadata() ActionMetadata {
	return ActionMetadata{
		Name:           "get_hosted_kubeconfig",
		Scope:          ScopeKube,
		Type:           TypeRead,
		ExecutionMode:  ExecutionModeSync,
		Description:    "Read one hosted-cluster admin kubeconfig from the management cluster and return the secret unchanged.",
		Authorization:  AuthorizationConfig{Approval: "none"},
		TargetTypes:    []string{TargetTypeMC},
		TimeoutSeconds: 30,
		Examples: []string{
			"zoa run get_hosted_kubeconfig --namespace cluster-00000000-0000-0000-0000-000000000000 --name demo-admin-kubeconfig --reason ROSAENG-1234",
		},
		Parameters: []ParameterDef{
			{Name: "namespace", Required: true, Description: "Hosted cluster namespace on the management cluster (cluster-<uid>)"},
			{Name: "name", Required: true, Description: "Admin kubeconfig secret name (<hosted-cluster-name>-admin-kubeconfig)"},
		},
		RBAC: &RBACConfig{
			ClusterScoped:   false,
			NamespaceParam:  "namespace",
			AllowSecretRead: true,
			Rules: []RBACRule{
				{APIGroups: []string{""}, Resources: []string{"secrets"}, Verbs: []string{"get"}},
			},
		},
	}
}

func (a *getHostedKubeconfigAction) Validate(_ context.Context, params *ExecutionParams) error {
	if err := ValidateRequiredParams(a.Metadata(), params.Params); err != nil {
		return err
	}
	namespace := strings.TrimSpace(params.Params["namespace"])
	name := strings.TrimSpace(params.Params["name"])
	if err := validHostedAdminKubeconfig(namespace, name); err != nil {
		return err
	}
	if params.TargetType != "" && params.TargetType != TargetTypeMC {
		return fmt.Errorf("get_hosted_kubeconfig runs on the management cluster")
	}
	return nil
}

func (a *getHostedKubeconfigAction) Execute(ctx context.Context, params *ExecutionParams) (*ActionResult, error) {
	if err := a.Validate(ctx, params); err != nil {
		return nil, err
	}
	if params.KubeClient == nil {
		return nil, fmt.Errorf("kubernetes client is required")
	}
	namespace := strings.TrimSpace(params.Params["namespace"])
	name := strings.TrimSpace(params.Params["name"])
	secret, err := params.KubeClient.CoreV1().Secrets(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("getting secret %s/%s: %w", namespace, name, err)
	}
	raw := secret.Data[hostedKubeconfigKey]
	if len(raw) == 0 {
		return nil, fmt.Errorf("secret %s/%s has no %q key", namespace, name, hostedKubeconfigKey)
	}
	return &ActionResult{
		Success: true,
		Output: map[string]string{
			"namespace":  namespace,
			"name":       name,
			"kubeconfig": string(raw),
		},
		Summary: fmt.Sprintf("Read admin kubeconfig %s/%s", namespace, name),
	}, nil
}

func validHostedAdminKubeconfig(namespace, name string) error {
	if strings.Contains(namespace, "/") || strings.Contains(name, "/") {
		return fmt.Errorf("namespace and secret name must not contain /")
	}
	if !strings.HasPrefix(namespace, hostedKubeconfigNamespacePrefix) || len(namespace) <= len(hostedKubeconfigNamespacePrefix) {
		return fmt.Errorf("namespace %q must be a hosted cluster namespace (%s<uid>)", namespace, hostedKubeconfigNamespacePrefix)
	}
	if !strings.HasSuffix(name, hostedKubeconfigSecretSuffix) || len(name) <= len(hostedKubeconfigSecretSuffix) {
		return fmt.Errorf("secret %q must be a hosted cluster admin kubeconfig (*%s)", name, hostedKubeconfigSecretSuffix)
	}
	return nil
}
