package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "demo-cli",
	Short: "A CLI for managing the core-element-template development server.",
	Long: `The demo-cli is a command-line interface that allows you to start and manage the development server
for the core-element-template. It provides a simple way to serve the frontend and the API,
and it can be extended with additional commands to support other development tasks.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Hello from the demo CLI!")
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
