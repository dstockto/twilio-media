package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"twilio_attachments/internal/config"
	"twilio_attachments/internal/download"
	"twilio_attachments/internal/twilio"
)

func init() {
	rootCmd.AddCommand(grabCmd)
}

var grabCmd = &cobra.Command{
	Use:   "grab <profile> <sid>",
	Short: "Download Twilio Programmable Messaging message attachments by SID",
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

		fmt.Println("Downloading attachments…")
		fmt.Printf("Config:   %s\n", loadedFrom)
		fmt.Printf("Profile:  %s\n", profileName)
		fmt.Printf("Message:  %s\n", msg.SID)
		fmt.Printf("Out dir:  %s\n", absOutDir)
		fmt.Println()

		if len(media) == 0 {
			fmt.Println("No attachments found (message has no media).")
			return nil
		}

		saved := make([]string, 0, len(media))
		for i, m := range media {
			res, err := client.FetchMediaContent(cmd.Context(), m.URI)
			if err != nil {
				return fmt.Errorf("failed downloading media #%d (%s): %w", i+1, m.SID, err)
			}

			filename := download.FilenameHintFromHeaders(res.Header)
			contentType := res.Header.Get("Content-Type")

			if filename == "" {
				ext := twilio.ExtensionFromContentType(contentType)
				filename = fmt.Sprintf("%s-%s%s", msg.SID, m.SID, ext)
			}

			fullPath, werr := download.WriteResponseBodyToTimestampedFile(outDir, filename, res.Body)
			_ = res.Body.Close()
			if werr != nil {
				return fmt.Errorf("failed saving media #%d (%s): %w", i+1, m.SID, werr)
			}

			saved = append(saved, fullPath)
			fmt.Printf("Saved: %s\n", fullPath)
		}

		fmt.Println()
		fmt.Printf("Done. Downloaded %d file(s) to: %s\n", len(saved), absOutDir)
		return nil
	},
}
