package validation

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

// Registry is an ordered set of rules. Ordering is preserved in output so
// results are deterministic run-to-run.
type Registry struct {
	rules []Rule
}

func NewRegistry(rules ...Rule) *Registry {
	return &Registry{rules: rules}
}

func (r *Registry) Register(rule Rule) {
	r.rules = append(r.rules, rule)
}

func (r *Registry) Run(m *Manifest) []Finding {
	pod, hasPod := ExtractPodSpec(m)
	var findings []Finding
	for _, rule := range r.rules {
		findings = append(findings, rule.Check(m, pod, hasPod)...)
	}
	return findings
}
