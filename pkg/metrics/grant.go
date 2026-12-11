package metrics

import (
	"github.com/openshift-online/rosa-seaplane-zoa/pkg/breakglass"
	"github.com/openshift-online/rosa-seaplane-zoa/pkg/store"
)

// Grant operation steps on GrantCount (break-glass business metric).
// Worker lifecycle emits (expire) omit Step — see EmitGrant.
const (
	GrantStepRequest  = "request"
	GrantStepActivate = "activate"
)

// EmitGrant records one break-glass grant operation (sibling of EmitExecution for TA).
// step is omitted from EMF when empty (e.g. worker expire).
func EmitGrant(cluster, step, profile, status, approval, scope, typ string) {
	dims := map[string]string{
		"Cluster":  cluster,
		"Profile":  profile,
		"Status":   status,
		"Approval": approval,
		"Scope":    scope,
		"Type":     typ,
	}
	if step != "" {
		dims["Step"] = step
	}
	Emit(
		dims,
		map[string]MetricValue{
			"GrantCount": Count(1),
		},
	)
}

// EmitGrantForBreakglassRequest emits GrantCount dims from the grant row and profile catalog.
func EmitGrantForBreakglassRequest(cluster, step string, req *store.BreakglassRequest) {
	if req == nil || cluster == "" {
		return
	}
	scope, typ := "", ""
	if def, ok := breakglass.Get(req.Profile); ok {
		scope = def.Metadata.Scope
		typ = def.Metadata.Type
	}
	EmitGrant(cluster, step, req.Profile, string(req.Status), req.Approval, scope, typ)
}
