//go:build e2e

// CLI: zoa session get.

package e2e

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("zoa session get", func() {
	for _, tgt := range targets {
		tgt := tgt

		Describe(tgt.Name, func() {
			It("returns not_found for a missing session id", func() {
				ctx, err := resolveSessionE2EContext(tgt.TargetType)
				Expect(err).NotTo(HaveOccurred())

				out, err := runZoaAccessExpectFailure(
					"session", "get", ctx.Deployment+"/"+sessionGetProbeRawID,
				)
				Expect(err).NotTo(HaveOccurred(), out)
				Expect(out).To(ContainSubstring("session not found"))
			})
		})
	}
})
