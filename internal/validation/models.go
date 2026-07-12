package validation

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"gopkg.in/yaml.v3"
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

func (m *Manifest) ID() string {
	ns := m.Metadata.Namespace
	if ns == "" {
		ns = "default"
	}
	return fmt.Sprintf("%s/%s/%s", m.Kind, ns, m.Metadata.Name)
}

// ParseFile splits a multi-document YAML file (--- separated) and decodes each
// document into a Manifest. Empty documents and documents with no Kind are skipped.
func ParseFile(filename string, r io.Reader) ([]*Manifest, error) {
	var manifests []*Manifest
	dec := yaml.NewDecoder(bufio.NewReader(r))

	for i := 0; ; i++ {
		var m Manifest
		err := dec.Decode(&m)
		if err == io.EOF {
			break
		}
		if err != nil {
			return manifests, fmt.Errorf("%s: doc %d: %w", filename, i, err)
		}
		if strings.TrimSpace(m.Kind) == "" {
			continue // blank doc, or a doc that's just comments
		}
		m.SourceFile = filename
		m.DocIndex = i
		manifests = append(manifests, &m)
	}
	return manifests, nil
}
