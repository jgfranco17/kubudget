package validation

import (
	"fmt"
	"io"
	"text/tabwriter"
)

// WriteTable renders findings as an aligned plain-text table, sorted by
// severity implicitly (callers should pass findings pre-sorted if order matters).
func WriteTable(w io.Writer, findings []Finding) {
	if len(findings) == 0 {
		fmt.Fprintln(w, "no findings")
		return
	}
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "SEVERITY\tRULE\tRESOURCE\tMESSAGE")
	for _, f := range findings {
		resource := fmt.Sprintf("%s/%s/%s", f.Kind, nsOrDefault(f.Namespace), f.Name)
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", f.Severity, f.RuleID, resource, f.Message)
	}
	tw.Flush()
}

func nsOrDefault(ns string) string {
	if ns == "" {
		return "default"
	}
	return ns
}

// ExitCode returns non-zero if any finding is ERROR severity — for CI gating.
func ExitCode(findings []Finding) int {
	for _, f := range findings {
		if f.Severity == SeverityError {
			return 1
		}
	}
	return 0
}
