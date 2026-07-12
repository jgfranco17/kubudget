package validation

import (
	"fmt"
)

// Manifest is a raw K8s object: typed envelope fields plus an untyped spec tree.
// Callers use ExtractPodSpec to pull the pod template out of the spec, since the
// nesting depth of "containers" differs by Kind (Pod vs Deployment vs CronJob...).
type Manifest struct {
	APIVersion string                 `yaml:"apiVersion"`
	Kind       string                 `yaml:"kind"`
	Metadata   Metadata               `yaml:"metadata"`
	Spec       map[string]interface{} `yaml:"spec"`

	// SourceFile and DocIndex identify where this manifest came from, for reporting.
	SourceFile string
	DocIndex   int
}

type Metadata struct {
	Name      string            `yaml:"name"`
	Namespace string            `yaml:"namespace"`
	Labels    map[string]string `yaml:"labels"`
}

func (m *Manifest) Identity() string {
	ns := m.Metadata.Namespace
	if ns == "" {
		ns = "default"
	}
	return fmt.Sprintf("%s/%s/%s", m.Kind, ns, m.Metadata.Name)
}

// Container is the minimal container shape rules care about.
type Container struct {
	Name     string
	Image    string
	Requests map[string]string
	Limits   map[string]string
}

// PodSpec is the minimal pod-template shape rules care about, extracted from
// whatever depth it lives at for a given Kind.
type PodSpec struct {
	Containers   []Container
	NodeSelector map[string]string
	Tolerations  []map[string]interface{}
	Affinity     map[string]interface{}
}
