package cmd

import (
	"github.com/rogeecn/gosub/config"
	"github.com/rogeecn/gosub/service"
	"github.com/spf13/cobra"
)

func httpCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "http",
		Short: "Run the HTTP server",
		RunE:  httpCommandRunE,
	}
	return cmd
}

func httpCommandRunE(cmd *cobra.Command, args []string) error {
	if err := config.Load("gosub.toml"); err != nil {
		return err
	}

	return service.Serve()
}
