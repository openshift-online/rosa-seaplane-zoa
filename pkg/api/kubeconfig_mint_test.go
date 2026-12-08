package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/openshift-online/rosa-seaplane-zoa/pkg/config"
	"github.com/openshift-online/rosa-seaplane-zoa/pkg/executor"
	"github.com/openshift-online/rosa-seaplane-zoa/pkg/store"
)

func TestKubeconfigMint_WhenCallerIsAllowed_ItShouldReturnATokenAndNotStoreIt(t *testing.T) {
	const token = "minted-one-hour-token"
	audit := &auditCapturingStoreHandler{}
	s3 := &mockS3{objects: map[string]string{}}
	var logs bytes.Buffer
	h := kubeconfigMintHandler(t, audit, s3, []string{"arn:aws:iam::123456789012:role/platform-api"})
	h.logger = slog.New(slog.NewTextHandler(&logs, nil))
	h.mintKubeconfig = func(_ context.Context, admin []byte, name string) (string, error) {
		if string(admin) != "admin-kubeconfig-bytes" || name != "demo" {
			t.Fatalf("mint input admin=%q name=%q", admin, name)
		}
		return "apiVersion: v1\ntoken: " + token, nil
	}

	body := []byte(`{"namespace":"cluster-abc","secret":"demo-admin-kubeconfig"}`)
	req := httptest.NewRequest(http.MethodPost, PathKubeconfigMint, bytes.NewReader(body))
	req = attachAuthenticatedIdentityForTest(req, "arn:aws:sts::123456789012:assumed-role/platform-api/session", "123456789012")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), token) {
		t.Fatal("response missing the token")
	}
	if strings.Contains(logs.String(), token) || strings.Contains(logs.String(), "admin-kubeconfig-bytes") {
		t.Fatalf("logs contain credential material: %s", logs.String())
	}
	if len(s3.objects) != 0 {
		t.Fatalf("token was stored in the output bucket: %#v", s3.objects)
	}
	if len(audit.recorded) != 1 {
		t.Fatalf("audit entries %d", len(audit.recorded))
	}
	raw, _ := json.Marshal(audit.recorded[0])
	if strings.Contains(string(raw), token) {
		t.Fatalf("audit contains the token: %s", raw)
	}
	if audit.recorded[0].Action != kubeconfigMintAction || audit.recorded[0].StatusCode != http.StatusOK {
		t.Fatalf("audit entry %+v", audit.recorded[0])
	}
}

func TestKubeconfigMint_WhenCallerIsNotAllowed_ItShouldReject(t *testing.T) {
	audit := &auditCapturingStoreHandler{}
	h := kubeconfigMintHandler(t, audit, nil, []string{"arn:aws:iam::123456789012:role/platform-api"})
	called := false
	h.mintKubeconfig = func(context.Context, []byte, string) (string, error) {
		called = true
		return "token", nil
	}
	req := httptest.NewRequest(http.MethodPost, PathKubeconfigMint, strings.NewReader(`{"namespace":"cluster-abc","secret":"demo-admin-kubeconfig"}`))
	req = attachAuthenticatedIdentityForTest(req, "arn:aws:sts::123456789012:assumed-role/other/session", "123456789012")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
	if called {
		t.Fatal("mint ran for a denied caller")
	}
	if len(audit.recorded) != 1 || audit.recorded[0].StatusCode != http.StatusForbidden {
		t.Fatalf("audit %+v", audit.recorded)
	}
}

func TestKubeconfigMint_WhenTargetIsNotMC_ItShouldReject(t *testing.T) {
	h := kubeconfigMintHandler(t, &auditCapturingStoreHandler{}, nil, []string{"arn:aws:iam::123456789012:role/platform-api"})
	h.cfg.TargetType = "rc"
	req := httptest.NewRequest(http.MethodPost, PathKubeconfigMint, strings.NewReader(`{"namespace":"cluster-abc","secret":"demo-admin-kubeconfig"}`))
	req = attachAuthenticatedIdentityForTest(req, "arn:aws:sts::123456789012:assumed-role/platform-api/session", "123456789012")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
}

func kubeconfigMintHandler(t *testing.T, audit store.AuditStore, s3 S3Getter, callers []string) *Handler {
	t.Helper()
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "demo-admin-kubeconfig", Namespace: "cluster-abc"},
		Data:       map[string][]byte{"kubeconfig": []byte("admin-kubeconfig-bytes")},
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	exec := executor.New(fake.NewSimpleClientset(secret), nil, nil, nil, executor.ExecutorConfig{
		ArtifactBucket: "test-bucket",
		Region:         "us-east-1",
	}, logger)
	cfg := &config.Config{
		HandlerMode:           "api",
		ArtifactBucket:        "test-bucket",
		TargetCluster:         "mc01",
		TargetType:            "mc",
		KubeconfigMintCallers: callers,
	}
	return New(cfg, &mockExecStore{}, &mockSessionStore{}, &mockBreakglassServiceStore{}, audit, exec, s3, logger)
}
