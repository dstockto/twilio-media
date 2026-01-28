package cmd

import (
	"github.com/spf13/cobra"
)

const appName = "twilio-media"

var (
	configPath string

	rootCmd = &cobra.Command{
		Use:   appName,
		Short: "twilio-media downloads media attachments from Twilio Programmable Messaging",
		Long:  "twilio-media is a CLI tool focused on downloading message media (e.g., MMS attachments) from Twilio.",
	}
)

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.SilenceUsage = true

	rootCmd.PersistentFlags().StringVar(
		&configPath,
		"config",
		"",
		"path to config file (defaults to ~/.config/twilio-media/config.yaml)",
	)
}
