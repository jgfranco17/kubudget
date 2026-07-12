package validation

import (
	"errors"
	"fmt"
)

type Severity string

const (
	SeverityError Severity = "ERROR"
	SeverityWarn  Severity = "WARN"
	SeverityInfo  Severity = "INFO"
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
	return fmt.Sprintf("[%s][%s] %s", f.Severity, f.RuleID, f.Message)
}

var ViolationErr error = errors.New("kubudget validation err")

// Rule inspects a single manifest (and its extracted pod spec, if any) and
// returns zero or more findings. Implementations should be pure/stateless —
// the runner calls Check once per manifest, in registration order.
type Rule interface {
	Identity() string
	// Check receives the parsed manifest and, if the Kind has a pod template,
	// the extracted PodSpec (nil + hasPod=false otherwise). Rules that only
	// apply to pod-bearing kinds should return early when hasPod is false.
	Check(m *Manifest, pod *PodSpec, hasPod bool) []Finding
}

// RuleSet is an ordered set of rules. Ordering is preserved in output so
// results are deterministic run-to-run.
type RuleSet struct {
	rules []Rule
}

func (r *RuleSet) Register(rule Rule) {
	r.rules = append(r.rules, rule)
}

func (r *RuleSet) Run(m *Manifest) []Finding {
	pod, hasPod := ExtractPodSpec(m)
	var findings []Finding
	for _, rule := range r.rules {
		findings = append(findings, rule.Check(m, pod, hasPod)...)
	}
	return findings
}

// MissingLimitsRule flags containers with no resources.limits set at all.
// Unbounded containers can starve nodes and defeat scheduler bin-packing —
// especially costly on shared training/inference node pools.
type MissingLimitsRule struct{}

func (mlr *MissingLimitsRule) Identity() string { return "COST001" }

func (mlr *MissingLimitsRule) Check(m *Manifest, pod *PodSpec, hasPod bool) []Finding {
	if !hasPod {
		return nil
	}
	var findings []Finding
	for _, c := range pod.Containers {
		if len(c.Limits) == 0 {
			findings = append(findings, Finding{
				RuleID:    mlr.Identity(),
				Severity:  SeverityError,
				Kind:      m.Kind,
				Namespace: m.Metadata.Namespace,
				Name:      m.Metadata.Name,
				Message:   fmt.Sprintf("container %q has no resources.limits set", c.Name),
			})
		}
		if len(c.Requests) == 0 {
			findings = append(findings, Finding{
				RuleID:    mlr.Identity(),
				Severity:  SeverityWarn,
				Kind:      m.Kind,
				Namespace: m.Metadata.Namespace,
				Name:      m.Metadata.Name,
				Message:   fmt.Sprintf("container %q has no resources.requests set", c.Name),
			})
		}
	}
	return findings
}
