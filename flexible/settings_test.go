package main

import (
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

			if err := settings.InitAndValidate(&types.NoopLogger{}); err != nil {
				t.Fatal(err)
			}

			if got, ok := settings.Match(tt.routeKey, tt.alertType, &types.NoopLogger{}); !ok || got != tt.want {
				t.Errorf("got channel %q, want %q", got, tt.want)
			}
		})
	}
}
