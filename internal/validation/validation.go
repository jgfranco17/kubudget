package validation

import (
	"context"

	"github.com/jgfranco17/dev-tooling-go/logging"
	"github.com/jgfranco17/kubudget/internal/fileutils"
	"github.com/sirupsen/logrus"
)

type Checker struct {
	ruleset RuleSet
}

func New(ctx context.Context) *Checker {
	checks := RuleSet{}
	checker := &Checker{
		ruleset: checks,
	}
	return checker
}

func (c *Checker) Run(ctx context.Context, paths []string) ([]Finding, error) {
	logger := logging.FromContext(ctx)
	workspace := fileutils.RootDirFromContext(ctx)

	var findings []Finding
	logger.WithFields(logrus.Fields{
		"count": len(paths),
	}).Info("Validating manifests")

	var allManifests []Manifest
	for _, path := range paths {
		logger.WithField("path", path).Info("Validating manifest")
		manifestFile, err := workspace.Open(path)
		if err != nil {
			return findings, err
		}
		defer manifestFile.Close()

		contents, err := ParseFile(manifestFile)
		if err != nil {
			return findings, err
		}
		allManifests = append(allManifests, contents...)
	}
	logger.WithField("found", len(allManifests)).Debug("Parsed manifest documents")
	for _, m := range allManifests {
		logger.WithFields(logrus.Fields{
			"kind":      m.Kind,
			"namespace": m.Metadata.Namespace,
			"name":      m.Metadata.Name,
		}).Info("Validating manifest")
		findingFromManifest := c.ruleset.Run(&m)
		findings = append(findings, findingFromManifest...)
	}

	return findings, nil
}
