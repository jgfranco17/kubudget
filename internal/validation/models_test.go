package validation

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestManifestIdentity(t *testing.T) {
	tests := []struct {
		name     string
		manifest Manifest
		expected string
	}{
		{
			name: "with namespace",
			manifest: Manifest{
				Kind:     "Deployment",
				Metadata: Metadata{Namespace: "prod", Name: "api"},
			},
			expected: "Deployment/prod/api",
		},
		{
			name: "without namespace falls back to default",
			manifest: Manifest{
				Kind:     "Pod",
				Metadata: Metadata{Name: "worker"},
			},
			expected: "Pod/default/worker",
		},
		{
			name: "CronJob with explicit namespace",
			manifest: Manifest{
				Kind:     "CronJob",
				Metadata: Metadata{Namespace: "batch", Name: "cleanup"},
			},
			expected: "CronJob/batch/cleanup",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.manifest.Identity())
		})
	}
}
