package config

import (
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type AppConfig struct {
	Name               string
	Timeout            time.Duration
	Platforms          []string
	Verbose            bool
	NoCache            bool
	Format             string
	GitHubAPIToken     string
	TwitterBearerToken string
}

func RegisterFlags(cmd *cobra.Command) {
	cmd.Flags().StringP("name", "n", "", "Brand name to check")
	cmd.Flags().DurationP("timeout", "t", 10*time.Second, "Per-checker timeout")
	cmd.Flags().StringP("platforms", "p", "all", "Comma-separated list of platforms to check")
	cmd.Flags().BoolP("verbose", "v", false, "Enable debug logging")
	cmd.Flags().Bool("no-cache", false, "Disable session cache")
	cmd.Flags().StringP("format", "f", "tui", "Output format: tui, json, plain")

	cmd.Use = "brandcheck [name]"
	cmd.Args = cobra.MaximumNArgs(1)
}

func Load(cmd *cobra.Command) (AppConfig, error) {
	cfg := AppConfig{}

	if len(cmd.Flags().Args()) > 0 {
		cfg.Name = cmd.Flags().Args()[0]
	} else {
		name, err := cmd.Flags().GetString("name")
		if err != nil {
			return cfg, err
		}
		cfg.Name = name
	}

	cfg.Timeout = flagDurationOrEnv(cmd, "timeout", "BRANDCHECK_TIMEOUT", 10*time.Second)

	platforms := flagStringOrEnv(cmd, "platforms", "BRANDCHECK_PLATFORMS", "all")
	if platforms != "all" {
		cfg.Platforms = splitAndTrim(platforms)
	}

	cfg.Verbose = flagBoolOrEnv(cmd, "verbose", "BRANDCHECK_VERBOSE", false)

	cfg.NoCache = flagBoolOrEnv(cmd, "no-cache", "BRANDCHECK_NO_CACHE", false)

	cfg.Format = flagStringOrEnv(cmd, "format", "BRANDCHECK_FORMAT", "tui")

	cfg.GitHubAPIToken = os.Getenv("GITHUB_API_TOKEN")
	cfg.TwitterBearerToken = os.Getenv("TWITTER_BEARER_TOKEN")

	return cfg, nil
}

func flagStringOrEnv(cmd *cobra.Command, flag, env, defaultVal string) string {
	if cmd.Flags().Changed(flag) {
		val, err := cmd.Flags().GetString(flag)
		if err == nil {
			return val
		}
	}
	if v := os.Getenv(env); v != "" {
		return v
	}
	return defaultVal
}

func flagDurationOrEnv(cmd *cobra.Command, flag, env string, defaultVal time.Duration) time.Duration {
	if cmd.Flags().Changed(flag) {
		val, err := cmd.Flags().GetDuration(flag)
		if err == nil {
			return val
		}
	}
	if v := os.Getenv(env); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return defaultVal
}

func flagBoolOrEnv(cmd *cobra.Command, flag, env string, defaultVal bool) bool {
	if cmd.Flags().Changed(flag) {
		val, err := cmd.Flags().GetBool(flag)
		if err == nil {
			return val
		}
	}
	if v := os.Getenv(env); v != "" {
		switch strings.ToLower(v) {
		case "1", "true", "yes":
			return true
		case "0", "false", "no":
			return false
		}
	}
	return defaultVal
}

func splitAndTrim(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
