//go:build e2e

// BG: aws_read (aws scope) — STS, eks list, EC2 mutation deny on activate.
//
// EC2 IAM probes use aws ec2 … --dry-run with a real instance id (describe-instances). Dry-run asks
// AWS to authorize the call without changing the instance: allowed → DryRunOperation in stderr;
// denied → UnauthorizedOperation/AccessDenied. That exercises break-glass IAM without start/stop/terminate.

package e2e

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func breakglassAWSReadBody() string {
	return awsSTSSmoke() + `
aws eks list-clusters >/dev/null
` + awsEC2PickInstanceIDForDryRun() + awsDryRunEC2APIProbe("start-instances", false)
}

var _ = Describe("zoa break-glass aws_read", Serial, func() {
	for _, tgt := range targets {
		tgt := tgt

		Describe(tgt.Name, func() {
			BeforeEach(func() {
				skipUnlessLiveProfile(tgt, "aws_read")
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

				It("describes aws_read in the live catalog", Label("smoke"), func() {
					out := execBreakglassInBoundary(deployment, targetID, breakglassDescribeProfileScript("aws_read"), "5m")
					assertBreakglassProfileDescribeFromExec(out, "aws_read")
				})

				It("activates aws_read with STS, eks list, and ec2 dry-run deny", Label("smoke"), func() {
					execBreakglassInBoundary(deployment, targetID, breakglassProfileExecScript("aws_read", reasonValue, breakglassAWSReadBody()), "10m")
					assertBreakglassPS1AfterActivate(deployment, targetID, "aws_read")
				})
			})
		})
	}
})
