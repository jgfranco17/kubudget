package validation

import (
	"context"

	"github.com/jgfranco17/dev-tooling-go/logging"
	"github.com/jgfranco17/kubudget/internal/fileutils"
	"github.com/sirupsen/logrus"
)

type Enforcer struct {
	ruleset RuleSet
}

func New(ctx context.Context) *Enforcer {
	checks := RuleSet{
		rules: []Rule{
			&MissingLimitsRule{},
		},
	}
	checker := &Enforcer{
		ruleset: checks,
	}
	return checker
}

func (c *Enforcer) Run(ctx context.Context, paths []string) (Report, error) {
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
			return Report{findings: findings}, err
		}
		defer manifestFile.Close()

		contents, err := ParseFile(manifestFile)
		if err != nil {
			return Report{findings: findings}, err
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
		findingFromManifest := c.ruleset.Run(ctx, "", &m)
		findings = append(findings, findingFromManifest.ListAllFindings()...)
	}

	return Report{findings: findings}, nil
}
