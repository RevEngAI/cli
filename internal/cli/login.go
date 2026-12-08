package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/RevEngAI/cli/internal/config"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

const apiKeyEnvironmentVariable = "REVENG_API_KEY"

func newLoginCommand(configPath *string) *cobra.Command {
	var apiKey, host, portal string
	command := &cobra.Command{
		Use:   "login",
		Short: "Store and verify an API key",
		Long: "Store and verify an API key in the credentials file shared with the RevEng.AI Ghidra plugin.\n" +
			"The key is read from --api-key, $" + apiKeyEnvironmentVariable + ", or prompted for.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			settings := &config.Settings{Hostname: config.DefaultHost, PortalHostname: config.DefaultPortal}
			if existing, err := config.Load(*configPath); err == nil {
				settings = existing
			} else if !errors.Is(err, config.ErrNotLoggedIn) {
				return err
			}
			if host != "" {
				settings.Hostname = config.NormaliseHost(host)
			}
			if portal != "" {
				settings.PortalHostname = config.NormaliseHost(portal)
			}

			key, err := resolveAPIKey(cmd, apiKey)
			if err != nil {
				return err
			}
			settings.APIKey = key

			ctx, client := newClient(cmd.Context(), settings)
			user, _, err := client.IAMUsersAPI.GetMe(ctx).Execute()
			if err != nil {
				return fmt.Errorf("API key rejected by %s: %w", settings.Hostname, describeAPIError(err))
			}
			if err := config.Save(*configPath, settings); err != nil {
				return fmt.Errorf("saving credentials to %s: %w", *configPath, err)
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Logged in to %s as %s.\n", settings.Hostname, user.Email)
			return err
		},
	}
	command.Flags().StringVar(&apiKey, "api-key", "", "API key (prefer the prompt or $"+apiKeyEnvironmentVariable+")")
	command.Flags().StringVar(&host, "host", "", "API host (default "+config.DefaultHost+")")
	command.Flags().StringVar(&portal, "portal", "", "portal host (default "+config.DefaultPortal+")")
	return command
}

func resolveAPIKey(cmd *cobra.Command, flagValue string) (string, error) {
	key := flagValue
	if key == "" {
		key = os.Getenv(apiKeyEnvironmentVariable)
	}
	if key == "" {
		var err error
		key, err = promptAPIKey(cmd)
		if err != nil {
			return "", fmt.Errorf("reading API key: %w", err)
		}
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return "", errors.New(
			"API key is empty: pass --api-key, set $" + apiKeyEnvironmentVariable + ", or enter it at the prompt",
		)
	}
	return key, nil
}

func promptAPIKey(cmd *cobra.Command) (string, error) {
	if file, ok := cmd.InOrStdin().(*os.File); ok && term.IsTerminal(int(file.Fd())) {
		_, _ = fmt.Fprint(cmd.ErrOrStderr(), "API key: ") // The prompt is cosmetic; reading the key works without it.
		key, err := term.ReadPassword(int(file.Fd()))
		_, _ = fmt.Fprintln(cmd.ErrOrStderr()) // The prompt is cosmetic; reading the key works without it.
		return string(key), err
	}
	line, err := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
	if errors.Is(err, io.EOF) {
		return line, nil
	}
	return line, err
}
