// ABOUTME: Checks that every command of every component can parse its flags
// ABOUTME: Catches a shorthand that a command and one of its parents both define

package main

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/cli"
)

// pflag panics on such a clash only when a command runs and its flags are
// merged with its parents', so do that for every command.
func TestEveryCommandsFlagsMerge(t *testing.T) {
	var walk func(*testing.T, *cobra.Command)
	walk = func(t *testing.T, cmd *cobra.Command) {
		t.Run(cmd.Name(), func(t *testing.T) {
			require.NotPanics(t, func() {
				cmd.InitDefaultHelpFlag()
				cmd.InheritedFlags()
			})
			for _, sub := range cmd.Commands() {
				walk(t, sub)
			}
		})
	}
	for _, component := range []string{
		cli.ComponentPVM, cli.ComponentPVX, cli.ComponentPM, cli.ComponentPSC,
		cli.ComponentCpanm, cli.ComponentCarton, cli.ComponentPerlbrew, cli.ComponentPlenv,
	} {
		walk(t, cli.CreateRootCommand(component))
	}
}
