package generate

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGenerateRequiresInput(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"no arguments", []string{}},
		{"positional file", []string{"api.yaml"}},
		{"empty flags", []string{"--file=", "--url="}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := NewGenerateCmd()
			cmd.SetArgs(tc.args)
			cmd.SilenceErrors = true
			cmd.SilenceUsage = true

			require.EqualError(t, cmd.Execute(), "one of --file or --url is required")
		})
	}
}

// Recording must be safe without an Argvio client, whatever the inputs.
func TestRecordInput(t *testing.T) {
	for _, fromFile := range []bool{true, false} {
		for _, configFile := range []bool{true, false} {
			recordInput(context.Background(), fromFile, configFile)
		}
	}
}
