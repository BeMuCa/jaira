package cli

import (
	"fmt"

	"github.com/BeMuCa/jaira/core/board"
	"github.com/spf13/cobra"
)

// newGuideCmd prints what the block in AGENTS.md and CLAUDE.md leaves out. The
// block is sent with every request an agent makes; this is read once, by a
// session that works the board.
func newGuideCmd() *cobra.Command {
	var boardName string
	cmd := &cobra.Command{
		Use:   "guide",
		Short: "print the rules for working this board; read it before you touch a ticket",
		Long: `Prints every command and rule for working this board and what each of its
lanes is for. The jaira section of AGENTS.md and CLAUDE.md holds only what every
session needs and points here for the rest.

--board describes the lanes of another board ('jaira boards'). --json carries
the same text as "guide".`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			set, err := boardLanes(s, boardName)
			if err != nil {
				return err
			}
			text := board.Guide(s.WorkTree(), set.Facts())
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), map[string]any{"guide": text})
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), text)
			return err
		},
	}
	cmd.Flags().StringVar(&boardName, "board", "", "describe the lanes of this board")
	return cmd
}
