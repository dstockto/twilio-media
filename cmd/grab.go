package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"twilio_attachments/internal/config"
	"twilio_attachments/internal/twilio"
)

func init() {
	rootCmd.AddCommand(grabCmd)
}

var grabCmd = &cobra.Command{
	Use:   "grab <profile> <sid>",
	Short: "Find a Twilio Programmable Messaging message by SID and enumerate its attachments",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		profileName := args[0]
		sid := args[1]

		cfg, loadedFrom, err := config.Load(appName, configPath)
		if err != nil {
			return err
		}

		profile, ok := cfg.Profiles[profileName]
		if !ok {
			return fmt.Errorf("unknown profile %q. Available profiles: %s", profileName, config.AvailableProfiles(cfg))
		}

		if err := config.ValidateProfile(profileName, profile); err != nil {
			return err
		}

		outDir, err := config.EnsureDownloadDir(profile.DownloadDir)
		if err != nil {
			return err
		}
		absOutDir, _ := filepath.Abs(outDir)

		client := twilio.NewClient(twilio.ClientConfig{
			AccountSID: profile.AccountSID,
			APIKey:     profile.APIKey,
			APISecret:  profile.APISecret,
		})

		msg, err := client.FetchMessage(cmd.Context(), sid)
		if err != nil {
			return err
		}

		media, err := client.ListMessageMedia(cmd.Context(), sid)
		if err != nil {
			return err
		}

		fmt.Println("Phase 2: message found (no downloads performed yet)")
		fmt.Printf("Config:   %s\n", loadedFrom)
		fmt.Printf("Profile:  %s\n", profileName)
		fmt.Printf("SID:      %s\n", sid)
		fmt.Printf("Out dir:  %s\n", absOutDir)
		fmt.Println()
		fmt.Println("Message:")
		fmt.Printf("  SID:     %s\n", msg.SID)
		fmt.Printf("  Status:  %s\n", msg.Status)
		fmt.Printf("  From:    %s\n", msg.From)
		fmt.Printf("  To:      %s\n", msg.To)
		fmt.Printf("  Date:    %s\n", msg.DateCreated)
		fmt.Printf("  NumMedia:%s\n", msg.NumMedia)
		fmt.Println()
		fmt.Printf("Attachments (media): %d\n", len(media))
		for i, m := range media {
			ext := twilio.ExtensionFromContentType(m.ContentType)
			if ext == "" {
				ext = "(unknown)"
			}
			fmt.Printf("  %d) MediaSID=%s ContentType=%s Ext=%s\n", i+1, m.SID, m.ContentType, ext)
		}

		return nil
	},
}
