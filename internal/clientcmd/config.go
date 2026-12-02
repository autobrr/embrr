package clientcmd

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/autobrr/embrr/pkg/secret"

	"github.com/knadh/koanf/parsers/toml"
	"github.com/pkg/errors"
)

const (
	envServer = "EMBRR_SERVER"

	configDirName  = "embrr"
	configFileName = "config.toml"
)

type globalFlags struct {
	server string
	config string
}

// resolveServer returns the server URL from --server, then EMBRR_SERVER, then the config file.
func (a *App) resolveServer(g *globalFlags) (string, error) {
	if g.server != "" {
		return normalizeServer(g.server, "--server")
	}

	if v := strings.TrimSpace(a.Getenv(envServer)); v != "" {
		return normalizeServer(v, envServer)
	}

	path, explicit, err := a.configPath(g)
	if err != nil {
		return "", err
	}

	if path != "" {
		server, err := readConfigServer(path, explicit)
		if err != nil {
			return "", err
		}

		if server != "" {
			return normalizeServer(server, path)
		}
	}

	hint := "the config file"
	if path != "" {
		hint = path
	}

	return "", usagef("no server set: pass --server URL, set %s, or add server = \"https://example.com\" to %s", envServer, hint)
}

// configPath is the config file to read. explicit is true when the user named it, so a missing file
// is then an error instead of just no config.
func (a *App) configPath(g *globalFlags) (path string, explicit bool, err error) {
	if g.config != "" {
		return g.config, true, nil
	}

	dir, err := a.UserConfigDir()
	if err != nil {
		// No config directory is no config file, which only matters when nothing else names a server.
		return "", false, nil
	}

	return filepath.Join(dir, configDirName, configFileName), false, nil
}

func readConfigServer(path string, explicit bool) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) && !explicit {
			return "", nil
		}

		if explicit {
			return "", usagef("could not read config file: %s", err.Error())
		}

		return "", errors.Wrap(err, "could not read config file")
	}

	values, err := toml.Parser().Unmarshal(content)
	if err != nil {
		return "", errors.Wrapf(err, "could not parse config file: %s", path)
	}

	switch v := values["server"].(type) {
	case nil:
		return "", nil
	case string:
		return strings.TrimSpace(v), nil
	default:
		return "", errors.Errorf("invalid config file: %s: server must be a string", path)
	}
}

func normalizeServer(server, source string) (string, error) {
	normalized, err := secret.NormalizeServer(server)
	if err != nil {
		reason := strings.TrimSuffix(err.Error(), ": "+secret.ErrInvalidLink.Error())

		return "", usagef("invalid server URL '%s' from %s: %s", server, source, reason)
	}

	return normalized, nil
}
