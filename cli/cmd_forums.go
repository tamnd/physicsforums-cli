package cli

import (
	"github.com/spf13/cobra"
	"github.com/tamnd/physicsforums-cli/physicsforums"
)

func (a *App) forumsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "forums",
		Short: "List known PhysicsForums.com forums",
		RunE: func(cmd *cobra.Command, _ []string) error {
			forums := physicsforums.Forums()
			return a.render(forums)
		},
	}
}
