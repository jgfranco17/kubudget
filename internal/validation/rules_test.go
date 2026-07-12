package validation

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFindingString(t *testing.T) {
	f := Finding{RuleID: "COST001", Message: "container has no limits"}
	assert.Equal(t, "[COST001] container has no limits", f.String())
}

func TestFindingsString(t *testing.T) {
	tests := []struct {
		name     string
		findings Findings
		contains []string
	}{
		{
			name:     "empty findings",
			findings: Findings{},
			contains: []string{},
		},
		{
			name: "multiple findings",
			findings: Findings{
				{RuleID: "COST001", Message: "missing limits"},
				{RuleID: "COST001", Message: "missing requests"},
			},
			contains: []string{"[COST001] missing limits", "[COST001] missing requests"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := tc.findings.String()
			for _, want := range tc.contains {
				assert.Contains(t, s, want)
			}
		})
	}
}

func TestCollectFindings(t *testing.T) {
	findings := Findings{
		{RuleID: "COST001", Severity: SeverityHigh, Message: "no limits"},
		{RuleID: "COST001", Severity: SeverityMedium, Message: "no requests"},
	}

	report := CollectFindings("path/to/file.yaml", findings)

	assert.Equal(t, 2, report.Count())
	assert.Equal(t, findings, report.ListAllFindings())
}

func TestReport_Count(t *testing.T) {
	tests := []struct {
		name      string
		findings  Findings
		wantCount int
	}{
		{"empty", Findings{}, 0},
		{"single", Findings{{RuleID: "A"}}, 1},
		{"multiple", Findings{{RuleID: "A"}, {RuleID: "B"}, {RuleID: "C"}}, 3},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := CollectFindings("", tc.findings)
			assert.Equal(t, tc.wantCount, r.Count())
		})
	}
}

func TestReport_Summary(t *testing.T) {
	findings := Findings{
		{RuleID: "COST001", Severity: SeverityHigh, Message: "no limits"},
		{RuleID: "COST001", Severity: SeverityHigh, Message: "no limits 2"},
		{RuleID: "COST001", Severity: SeverityMedium, Message: "no requests"},
	}
	r := CollectFindings("", findings)
	summary := r.Summary()

	assert.Contains(t, summary, "2 high-severity findings")
	assert.Contains(t, summary, "1 medium-severity findings")
	assert.Contains(t, summary, "0 low-severity findings")
}

func TestReport_ListAllFindings(t *testing.T) {
	findings := Findings{
		{RuleID: "COST001", Severity: SeverityHigh},
		{RuleID: "COST001", Severity: SeverityMedium},
	}
	r := CollectFindings("", findings)
	assert.Equal(t, findings, r.ListAllFindings())
}

func TestMissingLimitsRule_Identity(t *testing.T) {
	rule := &MissingLimitsRule{}
	assert.Equal(t, "COST001", rule.Identity())
}

func TestMissingLimitsRule_Check(t *testing.T) {
	manifest := &Manifest{
		Kind:     "Deployment",
		Metadata: Metadata{Name: "api", Namespace: "prod"},
	}

	tests := []struct {
		name           string
		hasPod         bool
		pod            *PodSpec
		wantCount      int
		wantSeverities []Severity
	}{
		{
			name:      "no pod — skips entirely",
			hasPod:    false,
			pod:       nil,
			wantCount: 0,
		},
		{
			name:   "container with both limits and requests — no findings",
			hasPod: true,
			pod: &PodSpec{Containers: []Container{
				{
					Name:     "app",
					Limits:   map[string]string{"cpu": "500m"},
					Requests: map[string]string{"cpu": "100m"},
				},
			}},
			wantCount: 0,
		},
		{
			name:   "container missing limits only",
			hasPod: true,
			pod: &PodSpec{Containers: []Container{
				{
					Name:     "app",
					Limits:   nil,
					Requests: map[string]string{"cpu": "100m"},
				},
			}},
			wantCount:      1,
			wantSeverities: []Severity{SeverityHigh},
		},
		{
			name:   "container missing requests only",
			hasPod: true,
			pod: &PodSpec{Containers: []Container{
				{
					Name:     "app",
					Limits:   map[string]string{"cpu": "500m"},
					Requests: nil,
				},
			}},
			wantCount:      1,
			wantSeverities: []Severity{SeverityMedium},
		},
		{
			name:   "container missing both limits and requests",
			hasPod: true,
			pod: &PodSpec{Containers: []Container{
				{Name: "app"},
			}},
			wantCount:      2,
			wantSeverities: []Severity{SeverityHigh, SeverityMedium},
		},
		{
			name:   "multiple containers — findings per container",
			hasPod: true,
			pod: &PodSpec{Containers: []Container{
				{
					Name:     "sidecar",
					Limits:   map[string]string{"cpu": "100m"},
					Requests: map[string]string{"cpu": "50m"},
				},
				{Name: "app"},
			}},
			wantCount:      2,
			wantSeverities: []Severity{SeverityHigh, SeverityMedium},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rule := &MissingLimitsRule{}
			findings := rule.Check(manifest, tc.pod, tc.hasPod)

			assert.Len(t, findings, tc.wantCount)
			for i, sev := range tc.wantSeverities {
				assert.Equal(t, sev, findings[i].Severity)
				assert.Equal(t, rule.Identity(), findings[i].RuleID)
			}
		})
	}
}

func TestMissingLimitsRule_Check_MessageContent(t *testing.T) {
	rule := &MissingLimitsRule{}
	m := &Manifest{
		Kind:     "Deployment",
		Metadata: Metadata{Name: "api", Namespace: "prod"},
	}
	pod := &PodSpec{Containers: []Container{{Name: "mycontainer"}}}

	findings := rule.Check(m, pod, true)

	require.Len(t, findings, 2)
	assert.Contains(t, findings[0].Message, "mycontainer")
	assert.Contains(t, findings[0].Message, "resources.limits")
	assert.Contains(t, findings[1].Message, "mycontainer")
	assert.Contains(t, findings[1].Message, "resources.requests")

	for _, f := range findings {
		assert.Equal(t, "Deployment", f.Kind)
		assert.Equal(t, "prod", f.Namespace)
		assert.Equal(t, "api", f.Name)
	}
}

func TestRuleSet_Run(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		manifest  Manifest
		wantCount int
	}{
		{
			name: "non-pod kind produces no findings",
			manifest: Manifest{
				Kind:     "ConfigMap",
				Metadata: Metadata{Name: "cfg", Namespace: "default"},
				Spec:     map[string]any{"data": map[string]any{}},
			},
			wantCount: 0,
		},
		{
			name: "pod with missing resources produces findings",
			manifest: Manifest{
				Kind:     "Pod",
				Metadata: Metadata{Name: "pod", Namespace: "default"},
				Spec: map[string]any{
					"containers": []any{
						map[string]any{"name": "app", "image": "nginx"},
					},
				},
			},
			wantCount: 2,
		},
		{
			name: "deployment with all resources set produces no findings",
			manifest: Manifest{
				Kind:     "Deployment",
				Metadata: Metadata{Name: "api", Namespace: "prod"},
				Spec: map[string]any{
					"template": map[string]any{
						"spec": map[string]any{
							"containers": []any{
								map[string]any{
									"name":  "app",
									"image": "nginx",
									"resources": map[string]any{
										"limits":   map[string]any{"cpu": "500m"},
										"requests": map[string]any{"cpu": "100m"},
									},
								},
							},
						},
					},
				},
			},
			wantCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rs := RuleSet{rules: []Rule{&MissingLimitsRule{}}}
			report := rs.Run(ctx, "test.yaml", &tc.manifest)
			assert.Equal(t, tc.wantCount, report.Count())
		})
	}
}
