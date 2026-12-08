package main

import (
	"context"
	"fmt"
	"net/mail"
	"strings"

	api "github.com/slackmgr/core/restapi"
	"github.com/slackmgr/examples/flexible/config"
	common "github.com/slackmgr/types"
)

// configureRecipientRouting enables routing of alerts to single Slack users, as direct messages, according to
// cfg.RecipientRouting (RECIPIENT_ROUTING):
//
//   - "off" (default): recipient keys are ignored, and alerts are routed by route key
//   - "email": a recipient key that is an email address routes the alert to the Slack user with that address
//     (see emailRecipientResolver)
//
// The direct messages require the im:history, im:read and im:write bot scopes (see manifest.json in the core repo).
func configureRecipientRouting(cfg *config.Config, apiServer *api.Server) error {
	switch cfg.RecipientRouting {
	case config.RecipientRoutingOff:
		return nil
	case config.RecipientRoutingEmail:
		apiServer.WithRecipientResolver(common.RecipientResolverFunc(emailRecipientResolver))
		return nil
	default:
		return fmt.Errorf("invalid RECIPIENT_ROUTING %q: must be %q or %q", cfg.RecipientRouting,
			config.RecipientRoutingOff, config.RecipientRoutingEmail)
	}
}

// emailRecipientResolver resolves a recipient key that is an email address (e.g. jane@example.com) to the Slack
// user with that address. The API looks up the user, and rejects the alert if no Slack user has the address. Other
// keys resolve to no one, so the alert is routed by its route key.
//
// This resolver lets every client send to every user. A real resolver would typically map opaque keys (e.g. an
// employee ID) to users, and check that the principal (the authenticated client, nil without authentication) may
// send to the user, returning an error wrapping [common.ErrForbidden] if not.
func emailRecipientResolver(_ context.Context, alert *common.Alert, _ *common.Principal) (*common.Recipient, error) {
	key := strings.TrimSpace(alert.RecipientKey)

	if !isEmailAddress(key) {
		return nil, nil //nolint:nilnil // No recipient: the alert is routed by its route key.
	}

	return &common.Recipient{Email: key}, nil
}

// isEmailAddress reports whether s is a bare email address, such as jane@example.com.
func isEmailAddress(s string) bool {
	addr, err := mail.ParseAddress(s)

	return err == nil && addr.Address == s
}
