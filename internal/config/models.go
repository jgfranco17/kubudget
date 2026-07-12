package config

import (
	"context"
	"fmt"

	"github.com/jgfranco17/dev-tooling-go/logging"
	"github.com/jgfranco17/kubudget/internal/fileutils"
	"gopkg.in/yaml.v3"
)

type ProjectDefinition struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name,omitempty"`
	Version     string `yaml:"version"`
	Description string `yaml:"description,omitempty"`
	RepoUrl     string `yaml:"repo_url"`
}

func Load(ctx context.Context, path string) (ProjectDefinition, error) {
	logger := logging.FromContext(ctx)

	workspace := fileutils.RootDirFromContext(ctx)
	configFile, err := workspace.Open(path)
	if err != nil {
		return ProjectDefinition{}, fmt.Errorf("failed to open config file (%s): %w", path, err)
	}

	var cfg *ProjectDefinition
	decoder := yaml.NewDecoder(configFile)
	if err := decoder.Decode(&cfg); err != nil {
		return ProjectDefinition{}, fmt.Errorf("failed to load config (%s): %w", path, err)
	}
	logger.WithField("config", path).Debug("Loaded config from file")
	return *cfg, nil
}
