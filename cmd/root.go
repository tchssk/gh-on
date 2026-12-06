package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

// RootCmd returns the root "on" command.
func RootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "on <command>",
		Short: "Run commands on GitHub notifications",
		Long:  "Run a command on GitHub notifications that match a rule.",
		// Show "gh on" instead of just "on" in help and usage output.
		Annotations: map[string]string{
			cobra.CommandDisplayNameAnnotation: "gh on",
		},
		Version:       Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.SetVersionTemplate("gh on version {{.Version}}\n")

	root.AddCommand(RunCmd())
	root.AddCommand(StatusCmd())

	return root
}

func execute(ctx context.Context, root *cobra.Command, args []string) error {
	root.SetArgs(args)
	err := root.ExecuteContext(ctx)
	if err != nil {
		fmt.Fprintln(root.ErrOrStderr(), err)
	}
	return err
}

// Execute runs the root command with the process arguments and exits non-zero on failure.
// SIGINT and SIGTERM cancel the run, which also stops a running command.
func Execute() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := execute(ctx, RootCmd(), os.Args[1:])
	stop()
	if err != nil {
		os.Exit(1)
	}
}
