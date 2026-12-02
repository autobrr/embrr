package servercmd

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommandVersion(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want string
	}{
		{args: []string{"version"}, want: "Version: dev"},
		{args: []string{"version", "--output", "json"}, want: `"version":"dev"`},
	} {
		var out bytes.Buffer

		cmd := newRootCommand()
		cmd.SetOut(&out)
		cmd.SetArgs(tt.args)

		require.NoError(t, cmd.Execute())
		assert.Contains(t, out.String(), tt.want)
	}

	cmd := newRootCommand()
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"version", "--output", "yaml"})
	assert.Error(t, cmd.Execute())
}

func TestRoot_InvalidConfig(t *testing.T) {
	cmd := newRootCommand()
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"--config", "/does/not/exist.toml"})

	assert.Error(t, cmd.Execute())
}

func TestRoot_InvalidLogLevel(t *testing.T) {
	cmd := newRootCommand()
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"--log-level", "verbose"})

	assert.ErrorContains(t, cmd.Execute(), "--log-level")
}
