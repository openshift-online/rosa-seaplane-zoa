//go:build e2e

package e2e

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	. "github.com/onsi/gomega"
)

// auditExpectation is one row we expect in the deployment audit table after an activity phase.
// ExecutionID is used for TA runs and break-glass grant UUIDs (API recordAudit execution id).
// SessionID is matched with auditSessionIDsEquivalent (Access stores bare UUID; CLI uses deployment/uuid).
type auditExpectation struct {
	Action        string
	ExecutionID   string
	SessionID     string
	TargetCluster string
}

type auditEntry struct {
	Action        string `json:"action"`
	ExecutionID   string `json:"execution_id"`
	SessionID     string `json:"session_id"`
	TargetCluster string `json:"target_cluster"`
	StatusCode    int    `json:"status_code"`
}

// auditTrail collects expectations for a single Ordered walkthrough (plug-and-play closure).
type auditTrail struct {
	mu           sync.Mutex
	since        string
	expectations []auditExpectation
}

func newAuditTrail(since string) *auditTrail {
	if since == "" {
		since = "1h"
	}
	return &auditTrail{since: since}
}

func (t *auditTrail) Record(exp auditExpectation) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.expectations = append(t.expectations, exp)
}

func (t *auditTrail) snapshot() (since string, exps []auditExpectation) {
	t.mu.Lock()
	defer t.mu.Unlock()
	cp := make([]auditExpectation, len(t.expectations))
	copy(cp, t.expectations)
	return t.since, cp
}

func fetchAuditEntries(tgt target, since, limit, action, targetCluster string) ([]auditEntry, error) {
	args := []string{"audit", "-o", "json", "--since", since}
	if limit != "" {
		args = append(args, "--limit", limit)
	}
	if action != "" {
		args = append(args, "--action", action)
	}
	if targetCluster != "" {
		args = append(args, "-t", targetCluster)
	}
	out, err := runZoa(tgt, args...)
	if err != nil {
		return nil, fmt.Errorf("zoa audit: %w\n%s", err, out)
	}
	jsonStr := extractJSON(out)
	var list struct {
		Items []auditEntry `json:"items"`
	}
	if err := json.Unmarshal([]byte(jsonStr), &list); err != nil {
		return nil, fmt.Errorf("parse audit json: %w\n%s", err, out)
	}
	return list.Items, nil
}

func auditSessionRawID(sessionID string) string {
	if i := strings.LastIndex(sessionID, "/"); i >= 0 && i < len(sessionID)-1 {
		return sessionID[i+1:]
	}
	return sessionID
}

func auditSessionIDsEquivalent(a, b string) bool {
	if a == "" || b == "" {
		return a == b
	}
	if a == b {
		return true
	}
	return auditSessionRawID(a) == auditSessionRawID(b)
}

func auditEntryMatches(entry auditEntry, exp auditExpectation) bool {
	if exp.Action != "" && entry.Action != exp.Action {
		return false
	}
	if exp.ExecutionID != "" && entry.ExecutionID != exp.ExecutionID {
		return false
	}
	if exp.SessionID != "" && !auditSessionIDsEquivalent(entry.SessionID, exp.SessionID) {
		return false
	}
	if exp.TargetCluster != "" && entry.TargetCluster != "" && entry.TargetCluster != exp.TargetCluster {
		return false
	}
	return true
}

func auditEntriesContain(entries []auditEntry, exp auditExpectation) bool {
	for _, e := range entries {
		if auditEntryMatches(e, exp) {
			return true
		}
	}
	return false
}

// assertAuditExpectationEventually waits for a single audit row (TA, break-glass, session, etc.).
func assertAuditExpectationEventually(tgt target, since string, exp auditExpectation, timeout, interval time.Duration) {
	if since == "" {
		since = "1h"
	}
	Eventually(func(g Gomega) {
		entries, err := fetchAuditEntries(tgt, since, "200", exp.Action, exp.TargetCluster)
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(auditEntriesContain(entries, exp)).To(BeTrue(),
			"audit entry for %+v not in last %s of rows (have %d entries)", exp, since, len(entries))
	}, timeout, interval).Should(Succeed())
}

// assertAuditTrailEventually is the closure step for Ordered walkthroughs: every recorded expectation must appear.
func assertAuditTrailEventually(tgt target, trail *auditTrail, timeout, interval time.Duration) {
	since, exps := trail.snapshot()
	Expect(exps).NotTo(BeEmpty(), "audit trail has no expectations — record activity before closure")
	Eventually(func(g Gomega) {
		for _, exp := range exps {
			entries, err := fetchAuditEntries(tgt, since, "200", exp.Action, exp.TargetCluster)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(auditEntriesContain(entries, exp)).To(BeTrue(),
				"missing audit row %+v (window %s, %d entries returned)", exp, since, len(entries))
		}
	}, timeout, interval).Should(Succeed())
}
