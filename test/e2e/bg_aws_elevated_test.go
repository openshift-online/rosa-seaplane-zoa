//go:build e2e

// BG: aws_elevated (aws scope) — terminate dry-run allow; scoped ZOA API lambda immutability deny.
//
// EC2 terminate uses --dry-run like other bg_aws_* specs. Lambda has no dry-run: immutability probe
// re-applies the current function Description only (see awsElevatedLambdaZoaImmutabilityDenyProbe).

package e2e

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func breakglassAWSElevatedBody() string {
	return awsSTSSmoke() + `
aws eks list-clusters >/dev/null
` + awsEC2PickInstanceIDForDryRun() + awsElevatedEC2TerminateDryRunAllow() + awsElevatedBreakglassZoaAPILambdaFromRole() + awsElevatedLambdaZoaImmutabilityDenyProbe()
}

// awsElevatedEC2TerminateDryRunAllow — terminate-instances is elevated-only (not on aws_write).
func awsElevatedEC2TerminateDryRunAllow() string {
	return `
out=$(aws ec2 terminate-instances --instance-ids "$iid" --dry-run 2>&1) || true
echo "$out" | grep -Eiq 'DryRunOperation|dry-run' || {
  echo "expected DryRunOperation for ec2 terminate-instances --dry-run (elevated mutation class)" >&2
  echo "$out" >&2
  exit 1
}
`
}

// awsElevatedBreakglassZoaAPILambdaFromRole resolves the ZOA API Lambda name from the break-glass role.
//
// awsSTSSmoke leaves shell variable role=<assumed-role name> (e.g. us-east-1-xyz-zoa-bg-aws-elevated).
// rosa-seaplane IAM names that role and the API Lambda in the same account as
// {cluster_id}-zoa-bg-aws-* and {cluster_id}-zoa-api. Stripping the -bg-aws-* suffix and appending -api
// targets the API function this elevated policy must not mutate, without parsing ZOA_API_URL in bash.
func awsElevatedBreakglassZoaAPILambdaFromRole() string {
	return `
fn=""
case "$role" in
  *-bg-aws-read) fn="${role%-bg-aws-read}-api" ;;
  *-bg-aws-write) fn="${role%-bg-aws-write}-api" ;;
  *-bg-aws-elevated) fn="${role%-bg-aws-elevated}-api" ;;
  *)
    echo "cannot derive zoa api lambda name from break-glass role $role" >&2
    exit 1
    ;;
esac
aws lambda get-function --function-name "$fn" >/dev/null
`
}

// awsElevatedLambdaZoaImmutabilityDenyProbe — Lambda has no --dry-run for config updates. We call
// update-function-configuration with the current Description so a mistaken Allow still exercises the
// API (test fails) without changing live config or drifting Terraform state.
func awsElevatedLambdaZoaImmutabilityDenyProbe() string {
	return `
desc=$(aws lambda get-function-configuration --function-name "$fn" --query Description --output text 2>/dev/null || true)
out=$(aws lambda update-function-configuration --function-name "$fn" --description "$desc" 2>&1) || true
echo "$out" | grep -Eiq 'AccessDenied|not authorized|UnauthorizedOperation' || {
  echo "expected AccessDenied for lambda update-function-configuration on $fn (ZOA immutability)" >&2
  echo "$out" >&2
  exit 1
}
`
}

var _ = Describe("zoa break-glass aws_elevated", Serial, func() {
	for _, tgt := range targets {
		tgt := tgt

		Describe(tgt.Name, func() {
			BeforeEach(func() {
				skipUnlessLiveProfile(tgt, "aws_elevated")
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

				It("describes aws_elevated in the live catalog", Label("full"), func() {
					out := execBreakglassInBoundary(deployment, targetID, breakglassDescribeProfileScript("aws_elevated"), "5m")
					assertBreakglassProfileDescribeFromExec(out, "aws_elevated")
				})

				It("activates aws_elevated with STS, terminate dry-run, and scoped lambda immutability deny", Label("full"), func() {
					execBreakglassInBoundary(deployment, targetID, breakglassProfileExecScript("aws_elevated", reasonValue, breakglassAWSElevatedBody()), "15m")
					assertBreakglassPS1AfterActivate(deployment, targetID, "aws_elevated")
				})
			})
		})
	}
})
