package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/RevEngAI/cli/internal/config"
	sdk "github.com/RevEngAI/sdk-go/v4"
)

var version = "dev"

func newClient(ctx context.Context, settings *config.Settings) (context.Context, *sdk.APIClient) {
	configuration := sdk.NewConfiguration()
	configuration.Servers = sdk.ServerConfigurations{{URL: settings.Hostname}}
	configuration.UserAgent = userAgent()
	ctx = context.WithValue(ctx, sdk.ContextAPIKeys, map[string]sdk.APIKey{"APIKey": {Key: settings.APIKey}})
	return ctx, sdk.NewAPIClient(configuration)
}

// describeAPIError surfaces the server's message and trace ID, which the SDK only keeps in the raw body.
func describeAPIError(err error) error {
	apiErr, ok := errors.AsType[*sdk.GenericOpenAPIError](err)
	if !ok || len(apiErr.Body()) == 0 {
		return err
	}
	var body sdk.APIError
	if json.Unmarshal(apiErr.Body(), &body) != nil || body.Error.Message == "" {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(apiErr.Body())))
	}
	if body.Error.TraceId == "" {
		return fmt.Errorf("%w: %s", err, body.Error.Message)
	}
	return fmt.Errorf("%w: %s (trace ID %s)", err, body.Error.Message, body.Error.TraceId)
}

func userAgent() string {
	return "reveng-cli/" + version
}
