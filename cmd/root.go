package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/helderfarias/jt/internal/cli"
)

var showVersion bool
var showGui bool

func init() {
	rootCmd.PersistentFlags().BoolVarP(
		&showVersion,
		"version",
		"v",
		false,
		"Display version information",
	)

	rootCmd.PersistentFlags().BoolVarP(
		&showGui,
		"gui",
		"g",
		false,
		"Display GUI",
	)
}

var rootCmd = &cobra.Command{
	Use:   "jt [token]",
	Short: "Inspect and decode JWT tokens in the terminal",
	Long: `jt is a terminal tool for inspecting JSON Web Tokens (JWT).

A token can be provided as a command-line argument or piped through stdin.
By default, jt launches an interactive terminal interface for exploring
the token contents.`,
	Example: `  # Open the interactive viewer
  jt eyJhbGciOiJIUzI1NiJ9...

  # Read token from stdin
  cat token.txt | jt

  # Read token from clipboard (macOS)
  pbpaste | jt

  # Show the graphical interface
  jt -g

  # Show version
  jt --version`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if showVersion {
			return versionCmd.RunE(versionCmd, nil)
		}

		if showGui {
			return guiCmd.RunE(guiCmd, nil)
		}

		var raw string

		switch {
		case len(args) == 1:
			raw = args[0]

		case hasStdin():
			b, err := io.ReadAll(os.Stdin)
			if err != nil {
				return err
			}
			raw = strings.TrimSpace(string(b))

		default:
			return cmd.Help()
		}

		app := cli.NewApp(raw)
		return app.Run()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func hasStdin() bool {
	stat, err := os.Stdin.Stat()
	if err != nil {
		return false
	}

	return (stat.Mode() & os.ModeCharDevice) == 0
}
