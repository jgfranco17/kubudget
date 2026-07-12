package validation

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

// podSpecPath returns how many ".template.spec" hops separate a Kind's top-level
// spec from the actual pod spec. Pod has none; Deployment/StatefulSet/DaemonSet/Job
// have one; CronJob has two (spec.jobTemplate.spec.template.spec).
func podTemplateSpec(kind string, spec map[string]interface{}) map[string]interface{} {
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
	rawContainers, ok := raw["containers"].([]interface{})
	if !ok {
		return nil, false
	}

	ps := &PodSpec{
		NodeSelector: stringMap(raw["nodeSelector"]),
		Affinity:     toMap(raw["affinity"]),
	}
	if tols, ok := raw["tolerations"].([]interface{}); ok {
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

// --- small untyped-map helpers ---

func nestedMap(m map[string]interface{}, path ...string) map[string]interface{} {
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

func toMap(v interface{}) map[string]interface{} {
	m, _ := v.(map[string]interface{})
	return m
}

func stringMap(v interface{}) map[string]string {
	raw, ok := v.(map[string]interface{})
	if !ok {
		return nil
	}
	out := make(map[string]string, len(raw))
	for k, val := range raw {
		out[k] = asString(val)
	}
	return out
}

func asString(v interface{}) string {
	s, _ := v.(string)
	return s
}
