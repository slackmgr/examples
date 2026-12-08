package main

import (
	"testing"

	api "github.com/slackmgr/core/restapi"
	"github.com/slackmgr/examples/flexible/config"
	common "github.com/slackmgr/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigureRecipientRouting(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		mode    string
		wantErr string
	}{
		{name: "off", mode: config.RecipientRoutingOff},
		{name: "email", mode: config.RecipientRoutingEmail},
		{name: "invalid mode", mode: "ldap", wantErr: `invalid RECIPIENT_ROUTING "ldap"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := &config.Config{RecipientRouting: tt.mode}
			server := api.New(nil, &common.NoopLogger{}, nil)

			err := configureRecipientRouting(cfg, server)
			if tt.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tt.wantErr)
			}
		})
	}
}

func TestEmailRecipientResolver(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		key  string
		want *common.Recipient
	}{
		{name: "email address", key: "jane@example.com", want: &common.Recipient{Email: "jane@example.com"}},
		{name: "surrounding whitespace", key: " jane@example.com ", want: &common.Recipient{Email: "jane@example.com"}},
		{name: "not an email address", key: "jane", want: nil},
		{name: "address with a name", key: "Jane <jane@example.com>", want: nil},
		{name: "empty", key: "", want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			recipient, err := emailRecipientResolver(t.Context(), &common.Alert{RecipientKey: tt.key}, nil)
			require.NoError(t, err)
			assert.Equal(t, tt.want, recipient)
		})
	}
}
