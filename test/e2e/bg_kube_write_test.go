//go:build e2e

package e2e

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func breakglassKubeWriteBody() string {
	return kubectlAuthCanIMustBe("argocd", "delete", "pods", "yes") +
		kubectlAuthCanIMustBe("argocd", "get", "secrets", "no")
}

var _ = Describe("zoa break-glass kube_write", Serial, func() {
	for _, tgt := range targets {
		tgt := tgt

		Describe(tgt.Name, func() {
			BeforeEach(func() {
				skipUnlessLiveProfile(tgt, "kube_write")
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

				It("describes kube_write in the live catalog", Label("full"), func() {
					out := execBreakglassInBoundary(deployment, targetID, breakglassDescribeProfileScript("kube_write"), "5m")
					assertBreakglassProfileDescribeFromExec(out, "kube_write")
				})

				It("activates kube_write and proves allow/deny via auth can-i", Label("full"), func() {
					out := execBreakglassInBoundary(deployment, targetID, breakglassProfileExecScript("kube_write", reasonValue, breakglassKubeWriteBody()), "10m")
					Expect(extractBreakglassExecJSON(out, "kube_write")).NotTo(BeEmpty())
					assertBreakglassPS1AfterActivate(deployment, targetID, "kube_write")
				})

			})
		})
	}
})
