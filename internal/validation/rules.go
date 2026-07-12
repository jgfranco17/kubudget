package validation

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

type Severity string

const (
	SeverityHigh   Severity = "HIGH"
	SeverityMedium Severity = "MED"
	SeverityLow    Severity = "LOW"
)

type Finding struct {
	RuleID    string
	Severity  Severity
	Kind      string
	Namespace string
	Name      string
	Message   string
}

func (f Finding) String() string {
	return fmt.Sprintf("[%s] %s", f.RuleID, f.Message)
}

type Findings []Finding

func (f Findings) String() string {
	var sb strings.Builder
	for _, finding := range f {
		sb.WriteString(fmt.Sprintf("- %s\n", finding.String()))
	}
	return sb.String()
}

type Report struct {
	findings Findings
}

func CollectFindings(path string, findings Findings) Report {
	result := Report{
		findings: findings,
	}
	return result
}

func (f Report) ListAllFindings() Findings {
	return f.findings
}

func (f Report) Count() int {
	return len(f.findings)
}

func (f Report) Summary() string {
	counts := map[Severity]Findings{
		SeverityHigh:   {},
		SeverityMedium: {},
		SeverityLow:    {},
	}
	for _, finding := range f.findings {
		counts[finding.Severity] = append(counts[finding.Severity], finding)
	}

	summary := strings.Builder{}
	summary.WriteString("KUBUDGET VALIDATION SUMMARY:\n")
	summary.WriteString(fmt.Sprintf("%d high-severity findings\n", len(counts[SeverityHigh])))
	if highSevFindings := counts[SeverityHigh]; len(highSevFindings) > 0 {
		summary.WriteString(highSevFindings.String())
	}
	summary.WriteString(fmt.Sprintf("%d medium-severity findings\n", len(counts[SeverityMedium])))
	if medSevFindings := counts[SeverityMedium]; len(medSevFindings) > 0 {
		summary.WriteString(medSevFindings.String())
	}
	summary.WriteString(fmt.Sprintf("%d low-severity findings\n", len(counts[SeverityLow])))
	if lowSevFindings := counts[SeverityLow]; len(lowSevFindings) > 0 {
		summary.WriteString(lowSevFindings.String())
	}
	return summary.String()
}

var ViolationErr error = errors.New("kubudget violations found")

// Rule inspects a single manifest (and its extracted pod spec, if any) and
// returns zero or more findings. Implementations should be pure/stateless —
// the runner calls Check once per manifest, in registration order.
type Rule interface {
	// Identity returns a unique string identifier for this rule, used in output
	// for reporting and filtering.
	Identity() string

	// Check receives the parsed manifest and, if the Kind has a pod template,
	// the extracted PodSpec (nil + hasPod=false otherwise). Rules that only
	// apply to pod-bearing kinds should return early when hasPod is false.
	Check(m *Manifest, pod *PodSpec, hasPod bool) Findings
}

// RuleSet is an ordered set of rules. Ordering is preserved in output so
// results are deterministic run-to-run.
type RuleSet struct {
	rules []Rule
}

func (r *RuleSet) Register(rule Rule) {
	r.rules = append(r.rules, rule)
}

func (r *RuleSet) Run(ctx context.Context, path string, m *Manifest) Report {
	pod, hasPod := ExtractPodSpec(m)
	var findings Findings
	for _, rule := range r.rules {
		findings = append(findings, rule.Check(m, pod, hasPod)...)
	}
	return CollectFindings(path, findings)
}

// MissingLimitsRule flags containers with no resources.limits set at all.
// Unbounded containers can starve nodes and defeat scheduler bin-packing —
// especially costly on shared training/inference node pools.
type MissingLimitsRule struct{}

func (mlr *MissingLimitsRule) Identity() string { return "COST001" }

func (mlr *MissingLimitsRule) Check(m *Manifest, pod *PodSpec, hasPod bool) Findings {
	if !hasPod {
		return nil
	}
	var findings Findings
	for _, c := range pod.Containers {
		if len(c.Limits) == 0 {
			findings = append(findings, Finding{
				RuleID:    mlr.Identity(),
				Severity:  SeverityHigh,
				Kind:      m.Kind,
				Namespace: m.Metadata.Namespace,
				Name:      m.Metadata.Name,
				Message:   fmt.Sprintf("container %q has no 'resources.limits' field set", c.Name),
			})
		}
		if len(c.Requests) == 0 {
			findings = append(findings, Finding{
				RuleID:    mlr.Identity(),
				Severity:  SeverityMedium,
				Kind:      m.Kind,
				Namespace: m.Metadata.Namespace,
				Name:      m.Metadata.Name,
				Message:   fmt.Sprintf("container %q has no 'resources.requests' field set", c.Name),
			})
		}
	}
	return findings
}
