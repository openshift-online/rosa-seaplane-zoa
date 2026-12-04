//go:build e2e

// Order-dependent break-glass flows (Ginkgo Ordered): parallel grants + creds, list/history in shared session,
// peer-target activate denied (shared session), dedicated task 409+reactivate, audit closure.
// Laptop (Access): deployments/targets/session only; break-glass list/history runs in-boundary.

package e2e

import (
	"fmt"
	"os"
	"strconv"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("zoa break-glass session flow", Ordered, Serial, func() {
	for _, tgt := range targets {
		tgt := tgt

		Describe(tgt.Name, func() {
			var (
				deployment      string
				targetID        string
				flowKubeGrantID string
				flowAWSGrantID  string
				flowSessionID   string
				trail           *auditTrail
			)

			BeforeAll(func() {
				// breakglass_request for a reused grant may predate this Ordered run; 24h matches audit CLI default horizon.
				trail = newAuditTrail("24h")
			})

			BeforeEach(func() {
				skipUnlessBreakglassE2E()
				skipUnlessLiveProfile(tgt, "kube_read")
				skipUnlessLiveProfile(tgt, "aws_read")
				ctx, err := resolveSessionE2EContext(tgt.TargetType)
				Expect(err).NotTo(HaveOccurred())
				deployment = ctx.Deployment
				targetID = ctx.TargetID
			})

			It("activates kube and aws grants and validates live creds", Label("full"), func() {
				compound, sessionNew, err := ensureBreakglassBoundarySession(deployment, targetID, reasonValue)
				Expect(err).NotTo(HaveOccurred())
				flowSessionID = compound
				if sessionNew {
					trail.Record(auditExpectation{Action: "session_start", SessionID: compound})
				}
				script := breakglassParallelKubeAWSPromptScript(reasonValue)
				out, err := joinBoundaryExecScript(compound, script, "15m")
				Expect(err).NotTo(HaveOccurred(), out)
				assertBreakglassExecOK(out)
				flowKubeGrantID = parseBreakglassRequestIDFromMarker(out, "kube_read")
				flowAWSGrantID = parseBreakglassRequestIDFromMarker(out, "aws_read")
				Expect(flowKubeGrantID).NotTo(BeEmpty(), "kube_read grant id in exec markers:\n%s", out)
				Expect(flowAWSGrantID).NotTo(BeEmpty(), "aws_read grant id in exec markers:\n%s", out)
				recordBreakglassGrantAuditExpectations(trail, flowKubeGrantID, targetID)
				recordBreakglassGrantAuditExpectations(trail, flowAWSGrantID, targetID)
				assertBreakglassPS1AfterActivate(deployment, targetID, "kube_read", "aws_read")
			})

			It("lists and histories the grants created above with filters", Label("full"), func() {
				Expect(flowKubeGrantID).NotTo(BeEmpty(), "grant flow spec must run first in Ordered container")
				Expect(flowAWSGrantID).NotTo(BeEmpty())
				execBreakglassInBoundary(deployment, targetID, breakglassListHistoryScript(targetID, flowKubeGrantID, flowAWSGrantID), "10m")
			})

			It("denies activate of a grant that belongs to the peer target", Label("full"), func() {
				Expect(flowKubeGrantID).NotTo(BeEmpty(), "grant flow spec must run first in Ordered container")

				peerType := breakglassPeerTargetType(tgt.TargetType)
				Expect(peerType).NotTo(BeEmpty(), "unknown target type %q", tgt.TargetType)
				peerTargetID, err := peerTargetIDForType(deployment, peerType)
				if err != nil {
					Skip(fmt.Sprintf("peer target %q not in deployment targets: %v", peerType, err))
				}

				pollAttempts := breakglassPeerGrantPollAttemptsDefault
				if v := os.Getenv("E2E_BG_PEER_GRANT_POLL_ATTEMPTS"); v != "" {
					if n, parseErr := strconv.Atoi(v); parseErr == nil && n > 0 {
						pollAttempts = n
					}
				}

				compound, _, err := ensureBreakglassBoundarySession(deployment, targetID, reasonValue)
				Expect(err).NotTo(HaveOccurred())
				out, err := joinBoundaryExecScript(compound, breakglassPeerTargetActivateDeniedScript(peerTargetID, pollAttempts), breakglassPeerGrantPollJoinTimeout(pollAttempts))
				Expect(err).NotTo(HaveOccurred(), out)
				assertBreakglassExecFinished(out)
			})

			It("on a new boundary task: duplicate request hints activate and re-hydrates creds", Label("full"), func() {
				Expect(flowKubeGrantID).NotTo(BeEmpty(), "grant flow spec must run first in Ordered container")

				// Must not use execBreakglassInBoundary / ensureBreakglassBoundarySession here: grant stays
				// active on the target from the worker task above; this It needs a second ECS task.
				script := breakglassGrantAlreadyActiveReactivateScript("kube_read", reasonValue)
				out, dedicatedCompound, err := runDedicatedBoundaryExecScript(deployment, targetID, reasonValue, script, "15m")
				Expect(err).NotTo(HaveOccurred(), out)
				defer func() {
					_, _ = terminateDedicatedBoundarySession(dedicatedCompound)
				}()
				assertBreakglassExecOK(out)
			})

			It("audit trail closure records session and break-glass activity", Label("full"), func() {
				Expect(flowKubeGrantID).NotTo(BeEmpty(), "grant flow spec must run first in Ordered container")
				Expect(flowSessionID).NotTo(BeEmpty())
				assertAuditTrailEventually(tgt, trail, 2*time.Minute, 5*time.Second)
			})
		})
	}
})
