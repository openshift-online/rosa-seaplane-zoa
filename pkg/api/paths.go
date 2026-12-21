package api

// API version prefix for all ZOA HTTP resources (TA plane and Access plane).
const V0Prefix = "/api/v0"

// Trusted Action routes (HANDLER_MODE=api).
const (
	PathTrustedActions     = V0Prefix + "/trusted-actions"
	PathTrustedActionsRuns = V0Prefix + "/trusted-actions/runs"
)

// Platform routes (HANDLER_MODE=api) — cross-cutting; not under /trusted-actions.
const (
	PathAudit = V0Prefix + "/audit"
)

// Break-glass routes (HANDLER_MODE=api).
const (
	PathBreakglass         = V0Prefix + "/breakglass"
	PathBreakglassProfiles = PathBreakglass + "/profiles"
	PathBreakglassRequests = PathBreakglass + "/requests"
)

// Access / boundary routes (HANDLER_MODE=access). Same v0 prefix and error envelope as TA routes.
const (
	PathTargets            = V0Prefix + "/targets"
	PathSessions           = V0Prefix + "/sessions"
	PathSessionsByID       = PathSessions + "/{id}"
	PathSessionsStart      = V0Prefix + "/sessions/start"
	PathSessionsByID       = PathSessions + "/{id}"
	PathSessionsTerminate  = V0Prefix + "/sessions/terminate/"
	PathSessionsByID       = PathSessions + "/{id}"
	PathSessionsJoin       = V0Prefix + "/sessions/join/"
	PathSessionsByID       = PathSessions + "/{id}"
	PathSessionsExecAttach = V0Prefix + "/sessions/exec-attached/"
	PathSessionsByID       = PathSessions + "/{id}"
	PathApprove            = V0Prefix + "/approve/"
	PathReject             = V0Prefix + "/reject/"
)

// Operational routes (both handler modes).
const (
	PathHealth  = "/health"
	PathVersion = "/version"
)
