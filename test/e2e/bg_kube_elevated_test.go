//go:build e2e

package e2e

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func breakglassKubeElevatedBody() string {
	return kubectlAuthCanIMustBe("argocd", "get", "secrets", "yes") +
		kubectlAuthCanIMustBe("argocd", "create", "clusterrolebindings", "no") +
		kubectlAuthCanIMustBe("argocd", "patch", "secrets", "no")
}

var _ = Describe("zoa break-glass kube_elevated", Serial, func() {
	for _, tgt := range targets {
		tgt := tgt

		Describe(tgt.Name, func() {
			BeforeEach(func() {
				skipUnlessLiveProfile(tgt, "kube_elevated")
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

				It("describes kube_elevated in the live catalog", Label("full"), func() {
					out := execBreakglassInBoundary(deployment, targetID, breakglassDescribeProfileScript("kube_elevated"), "5m")
					assertBreakglassProfileDescribeFromExec(out, "kube_elevated")
				})

				It("activates kube_elevated and proves allow/deny via auth can-i", Label("full"), func() {
					Skip("kube_elevated activate needs executor AllowSecretRead for elevated profiles; skip until API Lambda is redeployed on this env")
					out := execBreakglassInBoundary(deployment, targetID, breakglassProfileExecScript("kube_elevated", reasonValue, breakglassKubeElevatedBody()), "10m")
					Expect(extractBreakglassExecJSON(out, "kube_elevated")).NotTo(BeEmpty())
					assertBreakglassPS1AfterActivate(deployment, targetID, "kube_elevated")
				})
			})
		})
	}
})
