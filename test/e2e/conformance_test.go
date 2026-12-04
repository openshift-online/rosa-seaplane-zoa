//go:build e2e

package e2e

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// E2E conformance — every TA and break-glass profile that the deployed Lambda registers on a target
// must appear in some ta_*_test.go or bg_*_test.go source (substring match on the entity name).
// When you add a catalog entity: copy an existing ta_* / bg_* file. Runtime: skipUnlessLive*
// skips specs when the Lambda image lags pkg/; once live on Lambda, conformance requires the file.
// RC and MC registries differ when TargetTypes restrict an entity to one endpoint.

func e2ePackageDir() string {
	if _, err := os.Stat("test/e2e"); err == nil {
		return "test/e2e"
	}
	return "."
}

func e2eTestFileContents(globPattern string) map[string]string {
	matches, err := filepath.Glob(filepath.Join(e2ePackageDir(), globPattern))
	Expect(err).NotTo(HaveOccurred())
	contents := make(map[string]string, len(matches))
	for _, f := range matches {
		data, readErr := os.ReadFile(f)
		Expect(readErr).NotTo(HaveOccurred(), f)
		contents[filepath.Base(f)] = string(data)
	}
	return contents
}

func catalogNameInE2ETestFiles(name string, fileContents map[string]string) bool {
	for _, content := range fileContents {
		if strings.Contains(content, name) {
			return true
		}
	}
	return false
}

var _ = Describe("e2e conformance", func() {
	for _, tgt := range targets {
		tgt := tgt

		Describe(tgt.Name, func() {
			It("every registered TA has a ta_* e2e test file", func() {
				taFileContents := e2eTestFileContents("ta_*_test.go")

				for _, ta := range liveActionNames(tgt) {
					Expect(catalogNameInE2ETestFiles(ta, taFileContents)).To(BeTrue(),
						"TA %q is registered on %s Lambda but has no ta_*_test.go e2e — "+
							"copy ta_getresource_test.go (or nearest scope) to ta_%s_test.go", ta, tgt.TargetType, ta)
				}
			})

			It("every live break-glass profile has a bg_* e2e test file", func() {
				bgFileContents := e2eTestFileContents("bg_*_test.go")

				for _, profile := range liveProfileNames(tgt) {
					Expect(catalogNameInE2ETestFiles(profile, bgFileContents)).To(BeTrue(),
						"profile %q is live on %s but has no bg_*_test.go e2e — copy bg_kube_read_test.go to bg_%s_test.go",
						profile, tgt.TargetType, profile)
				}
			})
		})
	}

	It("smoke tests cover both kube and aws scopes", func() {
		// Union scopes across all configured targets (RC-only / MC-only TAs may
		// split scopes between endpoints).
		taScope := make(map[string]string)
		for _, tgt := range targets {
			for name, scope := range liveActionScopes(tgt) {
				taScope[name] = scope
			}
		}

		hasKubeSmoke := false
		hasAWSSmoke := false

		for _, content := range e2eTestFileContents("ta_*_test.go") {
			if !strings.Contains(content, `Label("smoke")`) {
				continue
			}
			for ta, scope := range taScope {
				if strings.Contains(content, ta) {
					if scope == "kube" {
						hasKubeSmoke = true
					}
					if scope == "aws" {
						hasAWSSmoke = true
					}
				}
			}
		}

		Expect(hasKubeSmoke).To(BeTrue(), "smoke suite should include at least one kube-scoped TA")
		Expect(hasAWSSmoke).To(BeTrue(), "smoke suite should include at least one aws-scoped TA")
	})
})
