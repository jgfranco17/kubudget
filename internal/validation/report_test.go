package validation

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNsOrDefault(t *testing.T) {
	tests := []struct {
		name     string
		ns       string
		expected string
	}{
		{"empty string returns default", "", "default"},
		{"non-empty passes through", "prod", "prod"},
		{"kube-system passes through", "kube-system", "kube-system"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, nsOrDefault(tc.ns))
		})
	}
}

func TestWriteTable(t *testing.T) {
	tests := []struct {
		name     string
		findings []Finding
		contains []string
	}{
		{
			name:     "no findings",
			findings: []Finding{},
			contains: []string{"no findings"},
		},
		{
			name: "single finding",
			findings: []Finding{
				{
					Severity:  SeverityHigh,
					RuleID:    "COST001",
					Kind:      "Deployment",
					Namespace: "prod",
					Name:      "api",
					Message:   "container has no limits",
				},
			},
			contains: []string{"SEVERITY", "RULE", "RESOURCE", "MESSAGE", "HIGH", "COST001", "Deployment/prod/api", "container has no limits"},
		},
		{
			name: "namespace defaults to default in resource column",
			findings: []Finding{
				{
					Severity:  SeverityMedium,
					RuleID:    "COST001",
					Kind:      "Pod",
					Namespace: "",
					Name:      "worker",
					Message:   "missing requests",
				},
			},
			contains: []string{"Pod/default/worker"},
		},
		{
			name: "multiple findings all appear",
			findings: []Finding{
				{Severity: SeverityHigh, RuleID: "COST001", Kind: "Deployment", Namespace: "prod", Name: "api", Message: "no limits"},
				{Severity: SeverityMedium, RuleID: "COST001", Kind: "Deployment", Namespace: "prod", Name: "api", Message: "no requests"},
			},
			contains: []string{"HIGH", "MED", "no limits", "no requests"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf strings.Builder
			WriteTable(&buf, tc.findings)
			output := buf.String()
			for _, want := range tc.contains {
				assert.Contains(t, output, want)
			}
		})
	}
}

func TestExitCode(t *testing.T) {
	tests := []struct {
		name     string
		findings []Finding
		wantCode int
	}{
		{
			name:     "no findings returns 0",
			findings: []Finding{},
			wantCode: 0,
		},
		{
			name:     "only medium severity returns 0",
			findings: []Finding{{Severity: SeverityMedium}},
			wantCode: 0,
		},
		{
			name:     "only low severity returns 0",
			findings: []Finding{{Severity: SeverityLow}},
			wantCode: 0,
		},
		{
			name:     "high severity returns 1",
			findings: []Finding{{Severity: SeverityHigh}},
			wantCode: 1,
		},
		{
			name: "mixed severities with high returns 1",
			findings: []Finding{
				{Severity: SeverityMedium},
				{Severity: SeverityHigh},
				{Severity: SeverityLow},
			},
			wantCode: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.wantCode, ExitCode(tc.findings))
		})
	}
}
