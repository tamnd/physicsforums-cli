package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) listCmd() *cobra.Command {
	var forum string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List recent threads from a forum",
		RunE: func(cmd *cobra.Command, _ []string) error {
			limit := a.effectiveLimit(20)
			threads, err := a.client.List(cmd.Context(), forum, limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(threads, len(threads))
		},
	}
	cmd.Flags().StringVar(&forum, "forum", "quantum-physics", "forum slug (e.g. classical-physics, quantum-physics)")
	return cmd
}
