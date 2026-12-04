package breakglass

import (
	"strings"
	"testing"

	"github.com/openshift-online/rosa-seaplane-zoa/pkg/actions"
)

func TestAwsWriteProfile_WhenRegistered_ItShouldDocumentEc2AndRcOnlyDataPlaneReboots(t *testing.T) {
	def, ok := Get("aws_write")
	if !ok {
		t.Fatal("aws_write not registered")
	}
	capText := strings.Join(def.Metadata.Capabilities, " ")
	if !strings.Contains(capText, "EC2 start/stop/reboot on RC and MC") {
		t.Fatalf("expected EC2 on RC+MC in capabilities, got %v", def.Metadata.Capabilities)
	}
	if !strings.Contains(capText, "RC only: RDS ApplyPendingMaintenanceAction") {
		t.Fatalf("expected RC-only Aurora RDS/ElastiCache in capabilities, got %v", def.Metadata.Capabilities)
	}
	if len(def.Metadata.IAMComposition) != 1 || !strings.Contains(def.Metadata.IAMComposition[0], "Role:") {
		t.Fatalf("expected single role IAM line, got %v", def.Metadata.IAMComposition)
	}
}

func TestDescribeProfile_WhenAwsReadOnRc_ItShouldNotAppendTerraformPath(t *testing.T) {
	def, ok := Get("aws_read")
	if !ok {
		t.Fatal("aws_read not registered")
	}
	desc := DescribeProfile(def, actions.TargetTypeRC)
	for _, line := range desc.IAMComposition {
		if strings.Contains(line, "breakglass_iam.tf") || strings.HasPrefix(line, "IAM:") {
			t.Fatalf("unexpected IAM catalog line on RC aws_read: %q", line)
		}
	}
}
