package cli

import (
	"github.com/RevEngAI/cli/internal/config"
	"github.com/spf13/cobra"
)

func NewRootCommand() *cobra.Command {
	var configPath string
	root := &cobra.Command{
		Use:           "reveng",
		Short:         "RevEng.AI command-line interface",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	defaultPath, err := config.DefaultPath()
	if err != nil {
		defaultPath = ""
	}
	root.PersistentFlags().StringVar(&configPath, "config", defaultPath, "path to the credentials file")
	root.AddCommand(newLoginCommand(&configPath), newUploadCommand(&configPath))
	return root
}
