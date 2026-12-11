package metrics

import (
	"strings"
	"testing"

	"github.com/openshift-online/rosa-seaplane-zoa/pkg/store"
)

func TestEmitGrant_WhenRequestStep_ItShouldIncludeGrantDimensions(t *testing.T) {
	line := captureStdout(func() {
		EmitGrant("mc01", GrantStepRequest, "kube_read", "active", "approved", "kube", "read")
	})
	for _, dim := range []string{"GrantCount", "Step", "Profile", "Status", "Approval", "Scope", "Type", "kube_read", "active", "approved"} {
		if !strings.Contains(line, dim) {
			t.Fatalf("expected %q in EMF output: %s", dim, line)
		}
	}
}

func TestEmitGrant_WhenWorkerExpire_ItShouldOmitStepDimension(t *testing.T) {
	line := captureStdout(func() {
		EmitGrant("mc01", "", "kube_read", "expired", "approved", "kube", "read")
	})
	if strings.Contains(line, `"Step"`) {
		t.Fatalf("expected no Step dimension on expire emit: %s", line)
	}
	if !strings.Contains(line, "expired") {
		t.Fatalf("expected expired status in output: %s", line)
	}
}

func TestEmitGrantForBreakglassRequest_WhenPendingApproval_ItShouldEmitRowValues(t *testing.T) {
	req := &store.BreakglassRequest{
		Profile:  "aws_elevated",
		Status:   store.StatusPending,
		Approval: store.WorkflowApprovalPending,
	}
	line := captureStdout(func() {
		EmitGrantForBreakglassRequest("rc01", GrantStepRequest, req)
	})
	for _, want := range []string{"pending", "aws_elevated", GrantStepRequest} {
		if !strings.Contains(line, want) {
			t.Fatalf("expected %q in output: %s", want, line)
		}
	}
}
