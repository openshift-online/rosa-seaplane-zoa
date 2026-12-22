package cli

import (
	"github.com/spf13/cobra"
)

func newBreakglassHistoryCommand(global *GlobalOptions) *cobra.Command {
	opts := &breakglassListOpts{mine: false}
	cmd := &cobra.Command{
		Use:   "history",
		Short: "Break-glass requests across all operators",
		Long: helpListVsHistory + `

Includes an OPERATOR column in the default table. Optional --target filters one cluster.`,
		Example: `  zoa breakglass history
  zoa breakglass history --since 7d --status pending
  zoa breakglass history --operator slopezma --since 7d
  zoa breakglass history -t regional -o wide`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return listBreakglassRequests(cmd.Context(), global, opts)
		},
	}
	registerBreakglassHistoryFlags(cmd, opts, 50)
	return cmd
}
