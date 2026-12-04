//go:build e2e

// BG: aws_write (aws scope) — EC2 start/stop/reboot dry-run allow; terminate dry-run deny.
//
// Same EC2 --dry-run pattern as aws_read (see bg_aws_read_test.go): real iid, no mutations. write
// expects DryRunOperation on start/stop/reboot and deny on terminate-instances (elevated-only API).

package e2e

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func breakglassAWSWriteBody() string {
	return awsSTSSmoke() + `
aws eks list-clusters >/dev/null
` + awsEC2PickInstanceIDForDryRun() + awsWriteEC2MutationDryRunAllow() + awsWriteEC2TerminateDryRunDeny()
}

// awsWriteEC2MutationDryRunAllow probes start/stop/reboot (inline breakglass-write-mutations on RC and MC).
func awsWriteEC2MutationDryRunAllow() string {
	var b strings.Builder
	for _, api := range []string{"start-instances", "stop-instances", "reboot-instances"} {
		b.WriteString(awsDryRunEC2APIProbe(api, true))
	}
	return b.String()
}

// aws_write must not include ec2:TerminateInstances (elevated / PowerUser only).
func awsWriteEC2TerminateDryRunDeny() string {
	return `
out=$(aws ec2 terminate-instances --instance-ids "$iid" --dry-run 2>&1) || true
echo "$out" | grep -Eiq 'UnauthorizedOperation|AccessDenied|not authorized' || {
  echo "expected deny for ec2 terminate-instances --dry-run on aws_write" >&2
  echo "$out" >&2
  exit 1
}
`
}

var _ = Describe("zoa break-glass aws_write", Serial, func() {
	for _, tgt := range targets {
		tgt := tgt

		Describe(tgt.Name, func() {
			BeforeEach(func() {
				skipUnlessLiveProfile(tgt, "aws_write")
			})

			Context("boundary", func() {
				var deployment, targetID string

				BeforeEach(func() {
					skipUnlessBreakglassE2E()
					ctx, err := resolveSessionE2EContext(tgt.TargetType)
					Expect(err).NotTo(HaveOccurred())
					deployment = ctx.Deployment
					targetID = ctx.TargetID
				})

				It("describes aws_write in the live catalog", Label("full"), func() {
					out := execBreakglassInBoundary(deployment, targetID, breakglassDescribeProfileScript("aws_write"), "5m")
					assertBreakglassProfileDescribeFromExec(out, "aws_write")
				})

				It("activates aws_write with EC2 mutation dry-run allow and terminate dry-run deny", Label("full"), func() {
					execBreakglassInBoundary(deployment, targetID, breakglassProfileExecScript("aws_write", reasonValue, breakglassAWSWriteBody()), "10m")
					assertBreakglassPS1AfterActivate(deployment, targetID, "aws_write")
				})
			})
		})
	}
})
