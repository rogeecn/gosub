package cmd

import (
	"log"

	"github.com/spf13/cobra"
)

type CommandFunc func() *cobra.Command

func Execute() {
	rootCmd := &cobra.Command{
		Use:   "gosub",
		Short: "go subscriber link converter",
	}
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")

	subCmds := []CommandFunc{
		httpCommand,
	}

	for _, f := range subCmds {
		rootCmd.AddCommand(f())
	}

	err := rootCmd.Execute()
	if err != nil {
		log.Fatal(err)
	}
}
