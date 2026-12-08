// Package kubeconfigmint turns HyperShift's admin kubeconfig into a one-hour
// kubeconfig for a service account bound to cluster-admin.
//
// Temporary: remove this package when creators authenticate to the hosted
// kube-apiserver with their own AWS identity.
package kubeconfigmint

import (
	"context"
	"fmt"
	"strings"
	"time"

	authenticationv1 "k8s.io/api/authentication/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"

	"github.com/openshift-online/rosa-seaplane-zoa/pkg/awsarn"
)

const (
	// TokenLifetime is how long the service-account token in the returned kubeconfig works.
	TokenLifetime = time.Hour

	saNamespace = "openshift-cluster-creator"
	saName      = "cluster-creator"
	bindingName = "cluster-creator-cluster-admin"

	kubeconfigKey = "kubeconfig"
)

// Mint reads an admin kubeconfig, ensures the cluster-creator service account
// exists on that hosted cluster, and returns a new kubeconfig whose only
// credential is a one-hour token. The admin client certificate is not copied
// into the result.
func Mint(ctx context.Context, adminKubeconfig []byte, contextName string) (string, error) {
	if len(adminKubeconfig) == 0 {
		return "", fmt.Errorf("admin kubeconfig is empty")
	}
	restCfg, err := clientcmd.RESTConfigFromKubeConfig(adminKubeconfig)
	if err != nil {
		return "", fmt.Errorf("parse admin kubeconfig: %w", err)
	}
	client, err := kubernetes.NewForConfig(restCfg)
	if err != nil {
		return "", fmt.Errorf("hosted cluster client: %w", err)
	}
	return MintWithClient(ctx, client, adminKubeconfig, contextName)
}

// MintWithClient is Mint with an injected hosted-cluster client.
func MintWithClient(ctx context.Context, client kubernetes.Interface, adminKubeconfig []byte, contextName string) (string, error) {
	server, ca, err := serverAndCA(adminKubeconfig)
	if err != nil {
		return "", err
	}
	if err := ensureAccess(ctx, client); err != nil {
		return "", err
	}
	token, err := requestToken(ctx, client)
	if err != nil {
		return "", err
	}
	if contextName == "" {
		contextName = "cluster"
	}
	out, err := render(contextName, server, ca, token)
	if err != nil {
		return "", err
	}
	return out, nil
}

// KubeconfigFromSecret returns the embedded kubeconfig bytes from a HyperShift admin secret.
func KubeconfigFromSecret(secret *corev1.Secret) ([]byte, error) {
	if secret == nil || len(secret.Data) == 0 {
		return nil, fmt.Errorf("admin kubeconfig secret is empty")
	}
	if raw := secret.Data[kubeconfigKey]; len(raw) > 0 {
		return raw, nil
	}
	return nil, fmt.Errorf("admin kubeconfig secret %s/%s has no %q key", secret.Namespace, secret.Name, kubeconfigKey)
}

// ValidTarget reports whether namespace and secret name are the hosted-cluster admin kubeconfig.
func ValidTarget(namespace, secret string) bool {
	if !strings.HasPrefix(namespace, "cluster-") || len(namespace) <= len("cluster-") {
		return false
	}
	if strings.Contains(namespace, "/") || strings.Contains(secret, "/") {
		return false
	}
	return strings.HasSuffix(secret, "-admin-kubeconfig") && len(secret) > len("-admin-kubeconfig")
}

// CallerAllowed reports whether callerARN may mint a kubeconfig.
// An allow entry that is an IAM role ARN also matches assumed-role sessions of that role.
// An empty allow list matches nobody.
func CallerAllowed(callerARN string, allow []string) bool {
	callerARN = strings.TrimSpace(callerARN)
	if callerARN == "" {
		return false
	}
	for _, entry := range allow {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if callerARN == entry {
			return true
		}
		roleName, roleAccount := roleIdentity(entry)
		callerName, callerAccount := roleIdentity(callerARN)
		if roleName != "" && roleName == callerName && roleAccount != "" && roleAccount == callerAccount {
			return true
		}
	}
	return false
}

func ensureAccess(ctx context.Context, client kubernetes.Interface) error {
	_, err := client.CoreV1().Namespaces().Create(ctx, &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: saNamespace},
	}, metav1.CreateOptions{})
	if err != nil && !apierrors.IsAlreadyExists(err) {
		return fmt.Errorf("create service account namespace: %w", err)
	}
	_, err = client.CoreV1().ServiceAccounts(saNamespace).Create(ctx, &corev1.ServiceAccount{
		ObjectMeta: metav1.ObjectMeta{Name: saName, Namespace: saNamespace},
	}, metav1.CreateOptions{})
	if err != nil && !apierrors.IsAlreadyExists(err) {
		return fmt.Errorf("create service account: %w", err)
	}
	_, err = client.RbacV1().ClusterRoleBindings().Create(ctx, &rbacv1.ClusterRoleBinding{
		ObjectMeta: metav1.ObjectMeta{Name: bindingName},
		Subjects: []rbacv1.Subject{{
			Kind:      "ServiceAccount",
			Name:      saName,
			Namespace: saNamespace,
		}},
		RoleRef: rbacv1.RoleRef{
			APIGroup: "rbac.authorization.k8s.io",
			Kind:     "ClusterRole",
			Name:     "cluster-admin",
		},
	}, metav1.CreateOptions{})
	if err != nil && !apierrors.IsAlreadyExists(err) {
		return fmt.Errorf("bind service account to cluster-admin: %w", err)
	}
	return nil
}

func requestToken(ctx context.Context, client kubernetes.Interface) (string, error) {
	seconds := int64(TokenLifetime / time.Second)
	token, err := client.CoreV1().ServiceAccounts(saNamespace).CreateToken(ctx, saName, &authenticationv1.TokenRequest{
		Spec: authenticationv1.TokenRequestSpec{ExpirationSeconds: &seconds},
	}, metav1.CreateOptions{})
	if err != nil {
		return "", fmt.Errorf("request service account token: %w", err)
	}
	if token.Status.Token == "" {
		return "", fmt.Errorf("service account token response was empty")
	}
	return token.Status.Token, nil
}

func serverAndCA(adminKubeconfig []byte) (string, []byte, error) {
	cfg, err := clientcmd.Load(adminKubeconfig)
	if err != nil {
		return "", nil, fmt.Errorf("load admin kubeconfig: %w", err)
	}
	contextName := cfg.CurrentContext
	ctx := cfg.Contexts[contextName]
	if ctx == nil && len(cfg.Contexts) == 1 {
		for _, c := range cfg.Contexts {
			ctx = c
		}
	}
	if ctx == nil {
		return "", nil, fmt.Errorf("admin kubeconfig has no current context")
	}
	cluster := cfg.Clusters[ctx.Cluster]
	if cluster == nil || cluster.Server == "" {
		return "", nil, fmt.Errorf("admin kubeconfig has no API server")
	}
	if len(cluster.CertificateAuthorityData) == 0 {
		return "", nil, fmt.Errorf("admin kubeconfig has no embedded CA")
	}
	return cluster.Server, cluster.CertificateAuthorityData, nil
}

func render(name, server string, ca []byte, token string) (string, error) {
	cfg := clientcmdapi.Config{
		Clusters: map[string]*clientcmdapi.Cluster{
			name: {Server: server, CertificateAuthorityData: ca},
		},
		AuthInfos: map[string]*clientcmdapi.AuthInfo{
			name: {Token: token},
		},
		Contexts: map[string]*clientcmdapi.Context{
			name: {Cluster: name, AuthInfo: name},
		},
		CurrentContext: name,
	}
	raw, err := clientcmd.Write(cfg)
	if err != nil {
		return "", fmt.Errorf("render kubeconfig: %w", err)
	}
	if strings.Contains(string(raw), "client-certificate-data") {
		return "", fmt.Errorf("rendered kubeconfig still contains a client certificate")
	}
	return string(raw), nil
}

// roleIdentity returns the role name and account for an IAM role ARN or an assumed-role session ARN.
func roleIdentity(arn string) (name, account string) {
	account = awsarn.AccountID(arn)
	const roleMarker = ":role/"
	if i := strings.Index(arn, roleMarker); i >= 0 {
		path := arn[i+len(roleMarker):]
		if slash := strings.LastIndex(path, "/"); slash >= 0 {
			return path[slash+1:], account
		}
		return path, account
	}
	const assumedMarker = ":assumed-role/"
	if i := strings.Index(arn, assumedMarker); i >= 0 {
		rest := arn[i+len(assumedMarker):]
		name, _, _ := strings.Cut(rest, "/")
		return name, account
	}
	return "", account
}
