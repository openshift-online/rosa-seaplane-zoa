package actions

import (
	"context"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/kubernetes/fake"
	clienttesting "k8s.io/client-go/testing"
)

func hostedCluster(name, namespace string) *unstructured.Unstructured {
	return &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "hypershift.openshift.io/v1beta1",
		"kind":       "HostedCluster",
		"metadata": map[string]any{
			"name":      name,
			"namespace": namespace,
		},
	}}
}

func hostedClusterClient(objs ...runtime.Object) *dynamicfake.FakeDynamicClient {
	gvr := schema.GroupVersionResource{Group: "hypershift.openshift.io", Version: "v1beta1", Resource: "hostedclusters"}
	return dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(), map[schema.GroupVersionResource]string{
		gvr: "HostedClusterList",
	}, objs...)
}

func TestGetHostedKubeconfig_WhenSecretIsTheAdminKubeconfig_ItShouldReturnTheFile(t *testing.T) {
	const file = "apiVersion: v1\nkind: Config\n"
	client := fake.NewSimpleClientset(
		&corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "pull-secret", Namespace: "cluster-abc"},
			Data:       map[string][]byte{"dockerconfigjson": []byte("{}")},
		},
		&corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "demo-admin-kubeconfig", Namespace: "cluster-abc"},
			Data:       map[string][]byte{hostedKubeconfigKey: []byte(file)},
		},
	)
	result, err := (&getHostedKubeconfigAction{}).Execute(context.Background(), &ExecutionParams{
		Params:        map[string]string{"namespace": "cluster-abc"},
		TargetType:    TargetTypeMC,
		KubeClient:    client,
		DynamicClient: hostedClusterClient(hostedCluster("demo", "cluster-abc")),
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

func TestGetHostedKubeconfig_WhenCustomKubeconfigIsAlsoPresent_ItShouldReturnTheAdminFile(t *testing.T) {
	const file = "apiVersion: v1\nkind: Config\nclusters:\n"
	const custom = "apiVersion: v1\nkind: Config\ncustom: true\n"
	client := fake.NewSimpleClientset(
		&corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "hcp-test-custom-admin-kubeconfig", Namespace: "cluster-abc"},
			Data:       map[string][]byte{hostedKubeconfigKey: []byte(custom)},
		},
		&corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "hcp-test-admin-kubeconfig", Namespace: "cluster-abc"},
			Data:       map[string][]byte{hostedKubeconfigKey: []byte(file)},
		},
		&corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "other-admin-kubeconfig", Namespace: "cluster-abc"},
			Data:       map[string][]byte{hostedKubeconfigKey: []byte("other")},
		},
	)
	result, err := (&getHostedKubeconfigAction{}).Execute(context.Background(), &ExecutionParams{
		Params:        map[string]string{"namespace": "cluster-abc"},
		TargetType:    TargetTypeMC,
		KubeClient:    client,
		DynamicClient: hostedClusterClient(hostedCluster("hcp-test", "cluster-abc")),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Success {
		t.Fatal("expected success")
	}
	if strings.Contains(result.Summary, file) || strings.Contains(result.Summary, custom) {
		t.Fatal("summary contains a kubeconfig")
	}
	output, ok := result.Output.(map[string]string)
	if !ok {
		t.Fatalf("output %#v", result.Output)
	}
	if output["kubeconfig"] != file || output["name"] != "hcp-test-admin-kubeconfig" {
		t.Fatalf("output name=%q", output["name"])
	}
}

func TestGetHostedKubeconfig_WhenOnlyTheCustomKubeconfigIsPresent_ItShouldReturnEmptyOutput(t *testing.T) {
	client := fake.NewSimpleClientset(&corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "hcp-test-custom-admin-kubeconfig", Namespace: "cluster-abc"},
		Data:       map[string][]byte{hostedKubeconfigKey: []byte("apiVersion: v1\nkind: Config\ncustom: true\n")},
	})
	result, err := (&getHostedKubeconfigAction{}).Execute(context.Background(), &ExecutionParams{
		Params:        map[string]string{"namespace": "cluster-abc"},
		TargetType:    TargetTypeMC,
		KubeClient:    client,
		DynamicClient: hostedClusterClient(hostedCluster("hcp-test", "cluster-abc")),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Success {
		t.Fatal("expected success")
	}
	output, ok := result.Output.(map[string]string)
	if !ok {
		t.Fatalf("output %#v", result.Output)
	}
	if _, found := output["kubeconfig"]; found {
		t.Fatalf("output contains a kubeconfig: %#v", output)
	}
}

func TestGetHostedKubeconfig_WhenTwoHostedClustersExist_ItShouldFail(t *testing.T) {
	_, err := (&getHostedKubeconfigAction{}).Execute(context.Background(), &ExecutionParams{
		Params:     map[string]string{"namespace": "cluster-abc"},
		TargetType: TargetTypeMC,
		KubeClient: fake.NewSimpleClientset(),
		DynamicClient: hostedClusterClient(
			hostedCluster("one", "cluster-abc"),
			hostedCluster("two", "cluster-abc"),
		),
	})
	if err == nil || !strings.Contains(err.Error(), "multiple HostedClusters") {
		t.Fatalf("error %v", err)
	}
}

func TestGetHostedKubeconfig_WhenNamespaceHasNoAdminKubeconfig_ItShouldReturnEmptyOutput(t *testing.T) {
	client := fake.NewSimpleClientset(&corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "pull-secret", Namespace: "cluster-abc"},
		Data:       map[string][]byte{"dockerconfigjson": []byte("{}")},
	})
	result, err := (&getHostedKubeconfigAction{}).Execute(context.Background(), &ExecutionParams{
		Params:        map[string]string{"namespace": "cluster-abc"},
		TargetType:    TargetTypeMC,
		KubeClient:    client,
		DynamicClient: hostedClusterClient(hostedCluster("demo", "cluster-abc")),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Success {
		t.Fatal("expected success")
	}
	output, ok := result.Output.(map[string]string)
	if !ok {
		t.Fatalf("output %#v", result.Output)
	}
	if _, found := output["kubeconfig"]; found {
		t.Fatalf("output contains a kubeconfig: %#v", output)
	}
}

func TestGetHostedKubeconfig_WhenHostedClusterListFails_ItShouldFail(t *testing.T) {
	dyn := hostedClusterClient()
	dyn.PrependReactor("list", "hostedclusters", func(clienttesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewNotFound(corev1.Resource("namespaces"), "cluster-missing")
	})
	_, err := (&getHostedKubeconfigAction{}).Execute(context.Background(), &ExecutionParams{
		Params:        map[string]string{"namespace": "cluster-missing"},
		TargetType:    TargetTypeMC,
		KubeClient:    fake.NewSimpleClientset(),
		DynamicClient: dyn,
	})
	if err == nil || !apierrors.IsNotFound(err) {
		t.Fatalf("error %v", err)
	}
}

func TestGetHostedKubeconfig_WhenNamespaceIsNotAHostedCluster_ItShouldReject(t *testing.T) {
	_, err := (&getHostedKubeconfigAction{}).Execute(context.Background(), &ExecutionParams{
		Params:     map[string]string{"namespace": "kube-system"},
		TargetType: TargetTypeMC,
		KubeClient: fake.NewSimpleClientset(),
	})
	if err == nil || !strings.Contains(err.Error(), "hosted cluster namespace") {
		t.Fatalf("error %v", err)
	}
}

func TestGetHostedKubeconfig_WhenTargetIsNotMC_ItShouldReject(t *testing.T) {
	err := (&getHostedKubeconfigAction{}).Validate(context.Background(), &ExecutionParams{
		Params:     map[string]string{"namespace": "cluster-abc"},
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
	_, err := (&getHostedKubeconfigAction{}).Execute(context.Background(), &ExecutionParams{
		Params:        map[string]string{"namespace": "cluster-abc"},
		TargetType:    TargetTypeMC,
		KubeClient:    client,
		DynamicClient: hostedClusterClient(hostedCluster("demo", "cluster-abc")),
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
	if len(meta.Parameters) != 1 || meta.Parameters[0].Name != "namespace" || !meta.Parameters[0].Required {
		t.Fatalf("parameters %#v", meta.Parameters)
	}
	if len(meta.RBAC.Rules) != 2 {
		t.Fatalf("rules %#v", meta.RBAC.Rules)
	}
	if meta.RBAC.Rules[0].Resources[0] != "hostedclusters" || !strings.Contains(strings.Join(meta.RBAC.Rules[0].Verbs, ","), "list") {
		t.Fatalf("hostedcluster rule %#v", meta.RBAC.Rules[0])
	}
	if meta.RBAC.Rules[1].Resources[0] != "secrets" || strings.Join(meta.RBAC.Rules[1].Verbs, ",") != "get" {
		t.Fatalf("secret rule %#v", meta.RBAC.Rules[1])
	}
}
