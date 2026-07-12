package validation

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"gopkg.in/yaml.v3"
)

// ParseFile splits a multi-document YAML file (--- separated) and decodes each
// document into a Manifest. Empty documents and documents with no Kind are skipped.
func ParseFile(filename string, r io.Reader) ([]Manifest, error) {
	var manifests []Manifest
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
		manifests = append(manifests, m)
	}
	return manifests, nil
}

// podSpecPath returns how many ".template.spec" hops separate a Kind's top-level
// spec from the actual pod spec. Pod has none; Deployment/StatefulSet/DaemonSet/Job
// have one; CronJob has two (spec.jobTemplate.spec.template.spec).
func podTemplateSpec(kind string, spec map[string]any) map[string]any {
	switch kind {
	case "Pod":
		return spec
	case "Deployment", "StatefulSet", "DaemonSet", "Job", "ReplicaSet":
		return nestedMap(spec, "template", "spec")
	case "CronJob":
		return nestedMap(spec, "jobTemplate", "spec", "template", "spec")
	default:
		// Unknown/CRD kind — best effort, try the Pod shape first.
		if _, ok := spec["containers"]; ok {
			return spec
		}
		return nestedMap(spec, "template", "spec")
	}
}

// ExtractPodSpec pulls containers/nodeSelector/tolerations/affinity out of a
// Manifest's spec tree. Returns (nil, false) for kinds with no pod template
// (ConfigMap, Service, PDB, etc.) — callers should skip pod-level rules on those.
func ExtractPodSpec(m *Manifest) (*PodSpec, bool) {
	raw := podTemplateSpec(m.Kind, m.Spec)
	if raw == nil {
		return nil, false
	}
	rawContainers, ok := raw["containers"].([]any)
	if !ok {
		return nil, false
	}

	ps := &PodSpec{
		NodeSelector: stringMap(raw["nodeSelector"]),
		Affinity:     toMap(raw["affinity"]),
	}
	if tols, ok := raw["tolerations"].([]any); ok {
		for _, t := range tols {
			if tm := toMap(t); tm != nil {
				ps.Tolerations = append(ps.Tolerations, tm)
			}
		}
	}

	for _, c := range rawContainers {
		cm := toMap(c)
		if cm == nil {
			continue
		}
		container := Container{
			Name:  asString(cm["name"]),
			Image: asString(cm["image"]),
		}
		if res := toMap(cm["resources"]); res != nil {
			container.Requests = stringMap(res["requests"])
			container.Limits = stringMap(res["limits"])
		}
		ps.Containers = append(ps.Containers, container)
	}
	return ps, true
}

func nestedMap(m map[string]any, path ...string) map[string]any {
	cur := m
	for _, key := range path {
		next := toMap(cur[key])
		if next == nil {
			return nil
		}
		cur = next
	}
	return cur
}

func toMap(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func stringMap(v any) map[string]string {
	raw, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	out := make(map[string]string, len(raw))
	for k, val := range raw {
		out[k] = asString(val)
	}
	return out
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}
