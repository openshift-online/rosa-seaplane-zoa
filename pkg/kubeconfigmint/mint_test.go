package kubeconfigmint

import (
	"context"
	"strings"
	"testing"

	authenticationv1 "k8s.io/api/authentication/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	clienttesting "k8s.io/client-go/testing"
	"k8s.io/client-go/tools/clientcmd"
)

func TestCallerAllowed(t *testing.T) {
	t.Parallel()
	role := "arn:aws:iam::123456789012:role/platform-api"
	session := "arn:aws:sts::123456789012:assumed-role/platform-api/session"
	other := "arn:aws:sts::123456789012:assumed-role/someone-else/session"

	if CallerAllowed(session, nil) {
		t.Fatal("empty allow list matched a caller")
	}
	if !CallerAllowed(session, []string{role}) {
		t.Fatal("role ARN should match its assumed-role session")
	}
	if !CallerAllowed(role, []string{role}) {
		t.Fatal("exact role ARN should match")
	}
	if CallerAllowed(other, []string{role}) {
		t.Fatal("a different role matched")
	}
	if CallerAllowed("", []string{role}) {
		t.Fatal("empty caller matched")
	}
}

func TestValidTarget(t *testing.T) {
	t.Parallel()
	if !ValidTarget("cluster-abc", "demo-admin-kubeconfig") {
		t.Fatal("expected hosted admin secret to be valid")
	}
	if ValidTarget("openshift-config", "demo-admin-kubeconfig") {
		t.Fatal("namespace outside cluster- was accepted")
	}
	if ValidTarget("cluster-abc", "pull-secret") {
		t.Fatal("non-admin secret was accepted")
	}
}

func TestMintWithClient_WhenAdminKubeconfigIsValid_ItShouldReturnATokenKubeconfig(t *testing.T) {
	t.Parallel()
	const token = "one-hour-token-value"
	client := fake.NewSimpleClientset()
	client.PrependReactor("create", "serviceaccounts", func(action clienttesting.Action) (bool, runtime.Object, error) {
		if action.GetSubresource() != "token" {
			return false, nil, nil
		}
		return true, &authenticationv1.TokenRequest{
			Status: authenticationv1.TokenRequestStatus{Token: token},
		}, nil
	})

	admin := adminKubeconfig(t)
	out, err := MintWithClient(context.Background(), client, []byte(admin), "demo")
	if err != nil {
		t.Fatalf("MintWithClient: %v", err)
	}
	if !strings.Contains(out, token) {
		t.Fatal("kubeconfig missing the one-hour token")
	}
	if !strings.Contains(out, "https://api.demo.example.com:6443") {
		t.Fatal("kubeconfig missing the API address")
	}
	if strings.Contains(out, "client-certificate-data") || strings.Contains(out, "ADMIN-CERT") {
		t.Fatal("kubeconfig contains the admin client certificate")
	}

	sa, err := client.CoreV1().ServiceAccounts(saNamespace).Get(context.Background(), saName, metav1.GetOptions{})
	if err != nil {
		t.Fatalf("service account: %v", err)
	}
	if sa.Name != saName {
		t.Fatalf("service account name %q", sa.Name)
	}
	if _, err := client.RbacV1().ClusterRoleBindings().Get(context.Background(), bindingName, metav1.GetOptions{}); err != nil {
		t.Fatalf("cluster role binding: %v", err)
	}
}

func TestKubeconfigFromSecret(t *testing.T) {
	t.Parallel()
	raw, err := KubeconfigFromSecret(&corev1.Secret{Data: map[string][]byte{kubeconfigKey: []byte("abc")}})
	if err != nil || string(raw) != "abc" {
		t.Fatalf("got %q, %v", raw, err)
	}
	if _, err := KubeconfigFromSecret(&corev1.Secret{Data: map[string][]byte{"other": []byte("x")}}); err == nil {
		t.Fatal("expected an error when the kubeconfig key is missing")
	}
}

func adminKubeconfig(t *testing.T) string {
	t.Helper()
	cfg, err := clientcmd.Load([]byte(`
apiVersion: v1
kind: Config
clusters:
- name: admin
  cluster:
    server: https://api.demo.example.com:6443
    certificate-authority-data: Q0E=
contexts:
- name: admin
  context:
    cluster: admin
    user: admin
current-context: admin
users:
- name: admin
  user:
    client-certificate-data: QURNSU4tQ0VSVA==
    client-key-data: S0VZ
`))
	if err != nil {
		t.Fatalf("load fixture: %v", err)
	}
	raw, err := clientcmd.Write(*cfg)
	if err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return string(raw)
}
