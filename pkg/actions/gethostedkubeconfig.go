package actions

import (
	"context"
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	hostedKubeconfigNamespacePrefix = "cluster-"
	hostedKubeconfigSecretSuffix    = "-admin-kubeconfig"
	hostedKubeconfigCustomSuffix    = "-custom-admin-kubeconfig"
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
		Description:    "Read the hosted-cluster admin kubeconfig from a management-cluster namespace and return the secret unchanged.",
		Authorization:  AuthorizationConfig{Approval: "none"},
		TargetTypes:    []string{TargetTypeMC},
		TimeoutSeconds: 30,
		Examples: []string{
			"zoa run get_hosted_kubeconfig --namespace cluster-00000000-0000-0000-0000-000000000000 --reason ROSAENG-1234",
		},
		Parameters: []ParameterDef{
			{Name: "namespace", Required: true, Description: "Hosted cluster namespace on the management cluster (cluster-<uid>). The action uses the secret in that namespace whose name ends with -admin-kubeconfig. A secret whose name ends with -custom-admin-kubeconfig is skipped."},
		},
		RBAC: &RBACConfig{
			ClusterScoped:   false,
			NamespaceParam:  "namespace",
			AllowSecretRead: true,
			Rules: []RBACRule{
				{APIGroups: []string{""}, Resources: []string{"secrets"}, Verbs: []string{"get", "list"}},
			},
		},
	}
}

func (a *getHostedKubeconfigAction) Validate(_ context.Context, params *ExecutionParams) error {
	if err := ValidateRequiredParams(a.Metadata(), params.Params); err != nil {
		return err
	}
	namespace := strings.TrimSpace(params.Params["namespace"])
	if strings.Contains(namespace, "/") {
		return fmt.Errorf("namespace must not contain /")
	}
	if !strings.HasPrefix(namespace, hostedKubeconfigNamespacePrefix) || len(namespace) <= len(hostedKubeconfigNamespacePrefix) {
		return fmt.Errorf("namespace %q must be a hosted cluster namespace (%s<uid>)", namespace, hostedKubeconfigNamespacePrefix)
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
	list, err := params.KubeClient.CoreV1().Secrets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing secrets in %s: %w", namespace, err)
	}
	var matches []corev1.Secret
	for _, secret := range list.Items {
		if isHostedAdminKubeconfigName(secret.Name) {
			matches = append(matches, secret)
		}
	}
	if len(matches) == 0 {
		return &ActionResult{
			Success: true,
			Output:  map[string]string{"namespace": namespace},
			Summary: fmt.Sprintf("No admin kubeconfig in namespace %s", namespace),
		}, nil
	}
	if len(matches) > 1 {
		return nil, fmt.Errorf("namespace %q has %d admin kubeconfig secrets", namespace, len(matches))
	}
	secret := matches[0]
	raw := secret.Data[hostedKubeconfigKey]
	if len(raw) == 0 {
		return nil, fmt.Errorf("secret %s/%s has no %q key", namespace, secret.Name, hostedKubeconfigKey)
	}
	return &ActionResult{
		Success: true,
		Output: map[string]string{
			"namespace":  namespace,
			"name":       secret.Name,
			"kubeconfig": string(raw),
		},
		Summary: fmt.Sprintf("Read admin kubeconfig %s/%s", namespace, secret.Name),
	}, nil
}

func isHostedAdminKubeconfigName(name string) bool {
	if strings.HasSuffix(name, hostedKubeconfigCustomSuffix) {
		return false
	}
	return strings.HasSuffix(name, hostedKubeconfigSecretSuffix) && len(name) > len(hostedKubeconfigSecretSuffix)
}
