package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Profiles map[string]Profile `mapstructure:"profiles"`
}

type Profile struct {
	AccountSID  string `mapstructure:"account_sid"`
	APIKey      string `mapstructure:"api_key"`
	APISecret   string `mapstructure:"api_secret"`
	DownloadDir string `mapstructure:"download_dir"`
}

func Load(appName string, explicitPath string) (cfg Config, loadedFrom string, err error) {
	v := viper.New()
	v.SetConfigType("yaml")

	if explicitPath != "" {
		v.SetConfigFile(explicitPath)
	} else {
		home, herr := os.UserHomeDir()
		if herr != nil {
			return Config{}, "", fmt.Errorf("failed to resolve home directory: %w", herr)
		}

		defaultPath := filepath.Join(home, ".config", appName, "config.yaml")
		v.SetConfigFile(defaultPath)
	}

	// Environment overrides (optional but handy):
	// e.g. TWILIO_MEDIA_PROFILES_SCREEN_API_SECRET=...
	replacer := strings.NewReplacer(".", "_")
	v.SetEnvKeyReplacer(replacer)
	v.SetEnvPrefix(strings.ToUpper(strings.ReplaceAll(appName, "-", "_")))
	v.AutomaticEnv()

	if rerr := v.ReadInConfig(); rerr != nil {
		var notFound viper.ConfigFileNotFoundError
		if errors.As(rerr, &notFound) {
			return Config{}, "", fmt.Errorf(
				"config file not found. Create it at %s (or pass --config <path>)",
				v.ConfigFileUsed(),
			)
		}
		return Config{}, "", fmt.Errorf("failed to read config %s: %w", v.ConfigFileUsed(), rerr)
	}

	if uerr := v.Unmarshal(&cfg); uerr != nil {
		return Config{}, "", fmt.Errorf("failed to parse config %s: %w", v.ConfigFileUsed(), uerr)
	}

	return cfg, v.ConfigFileUsed(), nil
}

func ValidateProfile(profileName string, p Profile) error {
	var missing []string

	if strings.TrimSpace(p.AccountSID) == "" {
		missing = append(missing, "account_sid")
	}
	if strings.TrimSpace(p.APIKey) == "" {
		missing = append(missing, "api_key")
	}
	if strings.TrimSpace(p.APISecret) == "" {
		missing = append(missing, "api_secret")
	}
	if strings.TrimSpace(p.DownloadDir) == "" {
		missing = append(missing, "download_dir")
	}

	if len(missing) > 0 {
		return fmt.Errorf("profile %q is missing required field(s): %s", profileName, strings.Join(missing, ", "))
	}
	return nil
}

func EnsureDownloadDir(dir string) (string, error) {
	if strings.TrimSpace(dir) == "" {
		return "", fmt.Errorf("download_dir is empty")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("failed to create download_dir %q: %w", dir, err)
	}
	return dir, nil
}

func AvailableProfiles(cfg Config) string {
	if len(cfg.Profiles) == 0 {
		return "(none)"
	}
	names := make([]string, 0, len(cfg.Profiles))
	for k := range cfg.Profiles {
		names = append(names, k)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}
