package cmd

import (
	"fmt"

	"github.com/helderfarias/jt/internal/gui"
	"github.com/spf13/cobra"
)

var guiCmd = &cobra.Command{
	Use:   "gui",
	Short: "Display GUI",
	RunE: func(cmd *cobra.Command, args []string) error {
		app := gui.NewApp()
		return app.Run()
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Display version information",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("v1.0.0")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(guiCmd)
	rootCmd.AddCommand(versionCmd)
}
