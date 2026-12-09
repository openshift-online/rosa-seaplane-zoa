package actions

import (
	"context"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestGetHostedKubeconfig_WhenSecretIsTheAdminKubeconfig_ItShouldReturnTheFile(t *testing.T) {
	const file = "apiVersion: v1\nkind: Config\n"
	client := fake.NewSimpleClientset(&corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "demo-admin-kubeconfig", Namespace: "cluster-abc"},
		Data:       map[string][]byte{hostedKubeconfigKey: []byte(file)},
	})
	action := &getHostedKubeconfigAction{}
	result, err := action.Execute(context.Background(), &ExecutionParams{
		Params:     map[string]string{"namespace": "cluster-abc", "name": "demo-admin-kubeconfig"},
		TargetType: TargetTypeMC,
		KubeClient: client,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Success {
		t.Fatal("expected success")
	}
	if strings.Contains(result.Summary, file) {
		t.Fatal("summary contains the kubeconfig")
	}
	output, ok := result.Output.(map[string]string)
	if !ok {
		t.Fatalf("output %#v", result.Output)
	}
	if output["kubeconfig"] != file || output["namespace"] != "cluster-abc" || output["name"] != "demo-admin-kubeconfig" {
		t.Fatalf("output %#v", output)
	}
}

func TestGetHostedKubeconfig_WhenNamespaceIsNotAHostedCluster_ItShouldReject(t *testing.T) {
	action := &getHostedKubeconfigAction{}
	_, err := action.Execute(context.Background(), &ExecutionParams{
		Params:     map[string]string{"namespace": "kube-system", "name": "demo-admin-kubeconfig"},
		TargetType: TargetTypeMC,
		KubeClient: fake.NewSimpleClientset(),
	})
	if err == nil || !strings.Contains(err.Error(), "hosted cluster namespace") {
		t.Fatalf("error %v", err)
	}
}

func TestGetHostedKubeconfig_WhenSecretIsNotAnAdminKubeconfig_ItShouldReject(t *testing.T) {
	action := &getHostedKubeconfigAction{}
	err := action.Validate(context.Background(), &ExecutionParams{
		Params:     map[string]string{"namespace": "cluster-abc", "name": "pull-secret"},
		TargetType: TargetTypeMC,
	})
	if err == nil || !strings.Contains(err.Error(), "admin kubeconfig") {
		t.Fatalf("error %v", err)
	}
}

func TestGetHostedKubeconfig_WhenTargetIsNotMC_ItShouldReject(t *testing.T) {
	action := &getHostedKubeconfigAction{}
	err := action.Validate(context.Background(), &ExecutionParams{
		Params:     map[string]string{"namespace": "cluster-abc", "name": "demo-admin-kubeconfig"},
		TargetType: TargetTypeRC,
	})
	if err == nil || !strings.Contains(err.Error(), "management cluster") {
		t.Fatalf("error %v", err)
	}
}

func TestGetHostedKubeconfig_WhenKubeconfigKeyIsMissing_ItShouldFail(t *testing.T) {
	client := fake.NewSimpleClientset(&corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "demo-admin-kubeconfig", Namespace: "cluster-abc"},
		Data:       map[string][]byte{"other": []byte("nope")},
	})
	action := &getHostedKubeconfigAction{}
	_, err := action.Execute(context.Background(), &ExecutionParams{
		Params:     map[string]string{"namespace": "cluster-abc", "name": "demo-admin-kubeconfig"},
		TargetType: TargetTypeMC,
		KubeClient: client,
	})
	if err == nil || !strings.Contains(err.Error(), hostedKubeconfigKey) {
		t.Fatalf("error %v", err)
	}
}

func TestGetHostedKubeconfig_Metadata(t *testing.T) {
	meta := (&getHostedKubeconfigAction{}).Metadata()
	if meta.Name != "get_hosted_kubeconfig" {
		t.Fatalf("name %s", meta.Name)
	}
	if len(meta.TargetTypes) != 1 || meta.TargetTypes[0] != TargetTypeMC {
		t.Fatalf("targets %v", meta.TargetTypes)
	}
	if meta.RBAC == nil || !meta.RBAC.AllowSecretRead {
		t.Fatal("expected secret read")
	}
}
