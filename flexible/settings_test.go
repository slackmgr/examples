package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slackmgr/types"
)

// TestSampleAPISettings checks that the sample files are valid, and route alerts as described in them.
func TestSampleAPISettings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		file, routeKey, alertType, want string
	}{
		{file: "_sample_api-settings.yaml", routeKey: "a-foo", want: "CXXXXXXXXXXX"},
		{file: "_sample_api-settings.yaml", routeKey: "unknown", want: "CZZZZZZZZZZZ"},
		{file: "_sample_api-settings-routes.yaml", routeKey: "a-foo", want: "CXXXXXXXXXXX"},
		{file: "_sample_api-settings-routes.yaml", routeKey: "service-a2", alertType: "compliance", want: "CXXXXXXXXXXY"},
		{file: "_sample_api-settings-routes.yaml", routeKey: "b", alertType: "compliance", want: "CZZZZZZZZZZY"},
		{file: "_sample_api-settings-routes.yaml", routeKey: "unknown", want: "CZZZZZZZZZZZ"},
	}

	for _, tt := range tests {
		t.Run(tt.file+" "+tt.routeKey+" "+tt.alertType, func(t *testing.T) {
			t.Parallel()

			settings, _, err := readAPISettings(tt.file)
			if err != nil {
				t.Fatal(err)
			}

			if got, ok := settings.Match(tt.routeKey, tt.alertType, &types.NoopLogger{}); !ok || got != tt.want {
				t.Errorf("got channel %q, want %q", got, tt.want)
			}
		})
	}
}

// TestReadAPISettingsRejectsInvalidFiles checks that mistakes in the file are errors, and not ignored.
func TestReadAPISettingsRejectsInvalidFiles(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, data, want string
	}{
		{name: "misspelled field", data: "routingRule: []", want: "field routingRule not found"},
		{name: "channel name", data: "routingRules: [{name: A, matchAll: true, channel: my-channel}]", want: "not a valid Slack channel ID"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "api-settings.yaml")
			if err := os.WriteFile(path, []byte(tt.data), 0o600); err != nil {
				t.Fatal(err)
			}

			if _, _, err := readAPISettings(path); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got error %v, want it to contain %q", err, tt.want)
			}
		})
	}
}
