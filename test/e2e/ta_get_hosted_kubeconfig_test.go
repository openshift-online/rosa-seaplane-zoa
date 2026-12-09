//go:build e2e

// TA: get_hosted_kubeconfig (kube scope, management cluster only).

package e2e

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("zoa run get_hosted_kubeconfig", func() {
	for _, tgt := range targets {
		tgt := tgt

		Describe(tgt.Name, func() {
			BeforeEach(func() {
				skipUnlessLiveAction(tgt, "get_hosted_kubeconfig")
			})

			It("describes get_hosted_kubeconfig in the live catalog", func() {
				assertActionDescribe(tgt, "get_hosted_kubeconfig")
			})

			It("rejects a namespace outside the hosted cluster prefix", func() {
				out := runActionExpectFailure(tgt, "get_hosted_kubeconfig", "--namespace", "kube-system", "--name", "demo-admin-kubeconfig")
				Expect(out).To(ContainSubstring("hosted cluster namespace"))
			})
		})
	}
})
