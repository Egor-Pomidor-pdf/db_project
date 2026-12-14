// Package configfile loads service defaults, YAML overrides and environment variables.
package configfile

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
	"gopkg.in/yaml.v3"
)

// Load works from the workspace root as well as a service's own directory.
// An explicitly selected file must exist. Environment variables always win.
func Load(defaults []byte, dst any) error {
	if err := yaml.Unmarshal(defaults, dst); err != nil {
		return fmt.Errorf("embedded config: %w", err)
	}
	path, explicit := os.LookupEnv("CONFIG_PATH")
	if !explicit {
		path = "config/config.yaml"
	}
	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		if !bytes.Equal(data, defaults) {
			if err = yaml.Unmarshal(data, dst); err != nil {
				return fmt.Errorf("config %s: %w", path, err)
			}
		}
	case explicit || !errors.Is(err, os.ErrNotExist):
		return fmt.Errorf("config: %w", err)
	}
	return cleanenv.ReadEnv(dst)
}
