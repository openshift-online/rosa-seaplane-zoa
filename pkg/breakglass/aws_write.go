package breakglass

import "github.com/openshift-online/rosa-seaplane-zoa/pkg/actions"

func init() {
	register(&Definition{
		Metadata: ProfileMetadata{
			Name:        "aws_write",
			Scope:       ScopeAWS,
			Type:        TypeWrite,
			Description: "ReadOnlyAccess plus EC2 start/stop/reboot on RC and MC; RDS/ElastiCache reboot on RC only.",
			Authorization: Authorization{
				Approval:            "none",
				DefaultGrantHours:   4,
				DefaultRequestHours: 24,
			},
			Capabilities: []string{
				"Includes ReadOnlyAccess (aws_read)",
				"EC2 start/stop/reboot on RC and MC",
				"RC only: RDS ApplyPendingMaintenanceAction, RebootDBInstance; ElastiCache RebootCacheCluster",
			},
			Restrictions: []string{
				"No elevated actions (EC2 terminate, PowerUser); use aws_elevated",
			},
			IAMComposition: []string{
				"Role: {cluster_id}-zoa-bg-aws-write",
			},
			TargetTypes: []string{actions.TargetTypeRC, actions.TargetTypeMC},
			Examples: []string{
				"zoa breakglass request aws_write --reason ROSAENG-1234",
				"zoa breakglass request aws_write --reason ROSAENG-1234 --wait",
				"zoa breakglass request aws_write --reason ROSAENG-1234 --wait --wait-timeout 10m --wait-poll-interval 1m",
			},
		},
	})
}
