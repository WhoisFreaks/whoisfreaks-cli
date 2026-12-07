package cli

import (
	"context"

	"github.com/WhoisFreaks/whoisfreaks-go"
	"github.com/spf13/cobra"
)

func (e *Env) Client() *whoisfreaks.APIClient {
	cfg := whoisfreaks.NewConfiguration()
	cfg.UserAgent = "whoisfreaks-cli/" + Version
	if e.BaseURL != "" {
		for i := range cfg.Servers {
			cfg.Servers[i].URL = e.BaseURL
		}
		for _, servers := range cfg.OperationServers {
			for i := range servers {
				servers[i].URL = e.BaseURL
			}
		}
	}
	return whoisfreaks.NewAPIClient(cfg)
}

func (e *Env) Ctx(cmd *cobra.Command) context.Context {
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	if e.APIKey != "" {
		ctx = context.WithValue(ctx, whoisfreaks.ContextAPIKeys, map[string]whoisfreaks.APIKey{"ApiKeyAuth": {Key: e.APIKey}})
	}
	return ctx
}
