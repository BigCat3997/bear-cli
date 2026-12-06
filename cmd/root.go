package cmd

import (
	_ "embed"
	"log/slog"
	"os"
	"strings"

	"bear_cli/cmd/ado"
	"bear_cli/cmd/aws"
	"bear_cli/cmd/godaddy"
	jenkinscmd "bear_cli/cmd/jenkins"
	"bear_cli/cmd/ps"
	"bear_cli/cmd/terraform"
	"bear_cli/internal/config"

	"github.com/spf13/cobra"
)

//go:embed assets/banner.txt
var banner string

func NewRootCommand(cfg config.Config) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "bear",
		Short: "A powerful automation toolkit for general DevOps purposes.",
		Long:  strings.TrimRight(banner, "\n") + "\n\nManage DevOps resources and infrastructure workflows from a single CLI.",
		// PersistentPreRun runs after arguments and flags parse successfully, so
		// usage is still shown for typos but not repeated after runtime failures
		// such as a rejected Jenkins request.
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			cmd.SilenceUsage = true
		},
	}
	rootCmd.AddCommand(GetVersionCmd())
	rootCmd.AddCommand(ps.NewCommand(cfg.Jenkins))
	rootCmd.AddCommand(ado.AdoCmd)
	rootCmd.AddCommand(aws.CodeCommitCmd)
	rootCmd.AddCommand(aws.DynamoDBCmd)
	rootCmd.AddCommand(aws.SecretCmd)
	rootCmd.AddCommand(godaddy.GoDaddyCmd)
	rootCmd.AddCommand(jenkinscmd.NewCommand(cfg.Jenkins))
	rootCmd.AddCommand(terraform.NewCommand(cfg.Terraform))
	return rootCmd
}

func Execute() {
	// slog's default logger uses the old "2006/01/02 15:04:05" layout. Use the
	// key=value text handler so every Bear log line looks the same:
	// time=2023-08-04T16:56:03.786-04:00 level=INFO msg="hello, world" user=jba
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))

	result, err := config.Load(config.LoadOptions{})
	if err != nil {
		fatal("load config", err)
	}

	rootCmd := NewRootCommand(result.Config)
	if err := rootCmd.Execute(); err != nil {
		fatal("command failed", err)
	}
}

func fatal(message string, err error) {
	slog.Error(message, "err", err)
	os.Exit(1)
}
