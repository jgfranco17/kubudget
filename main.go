package main

import (
	"encoding/json"
	"os"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"

	"github.com/jgfranco17/kubudget/cli/core"

	_ "embed" // Required for the //go:embed directive
)

//go:embed specs.json
var embeddedConfig []byte

type ProjectMetadata struct {
	Author      string `json:"author"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Version     string `json:"version"`
	Repository  string `json:"repository"`
}

func main() {
	var metadata ProjectMetadata
	if err := json.Unmarshal(embeddedConfig, &metadata); err != nil {
		// If it fails to parse, it's a critical error on our side
		// that the user cannot fix, so we fail loudly so it's clear.
		log.WithError(err).Panic("Failed to parse embedded configuration")
	}

	command := core.NewCommandRegistry(metadata.Name, metadata.Description, metadata.Version)
	commandsList := []*cobra.Command{
		core.GetValidate(),
	}
	command.RegisterCommands(commandsList)

	if err := command.Execute(); err != nil {
		log.WithError(err).Error("Command execution failed")
		os.Exit(1)
	}
}
