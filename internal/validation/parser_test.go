package validation

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseFile(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		wantCount     int
		wantKinds     []string
		wantErrSubstr string
	}{
		{
			name: "single document",
			input: `apiVersion: apps/v1
kind: Deployment
metadata:
  name: api
  namespace: default
`,
			wantCount: 1,
			wantKinds: []string{"Deployment"},
		},
		{
			name: "multi-document separated by ---",
			input: `apiVersion: v1
kind: Pod
metadata:
  name: pod-a
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: dep-b
`,
			wantCount: 2,
			wantKinds: []string{"Pod", "Deployment"},
		},
		{
			name: "blank document between real ones is skipped",
			input: `apiVersion: v1
kind: Pod
metadata:
  name: pod-a
---
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: dep-b
`,
			wantCount: 2,
			wantKinds: []string{"Pod", "Deployment"},
		},
		{
			name: "document without kind is skipped",
			input: `apiVersion: v1
metadata:
  name: nameless
---
apiVersion: v1
kind: ConfigMap
metadata:
  name: cfg
`,
			wantCount: 1,
			wantKinds: []string{"ConfigMap"},
		},
		{
			name:      "empty input returns empty slice",
			input:     "",
			wantCount: 0,
		},
		{
			name: "doc index is set on each manifest",
			input: `apiVersion: v1
kind: Pod
metadata:
  name: first
---
apiVersion: v1
kind: Pod
metadata:
  name: second
`,
			wantCount: 2,
		},
		{
			name:          "malformed YAML returns error",
			input:         "key: [\nbad yaml",
			wantErrSubstr: "doc 0",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			manifests, err := ParseFile(strings.NewReader(tc.input))

			if tc.wantErrSubstr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantErrSubstr)
				return
			}

			require.NoError(t, err)
			assert.Len(t, manifests, tc.wantCount)
			for i, kind := range tc.wantKinds {
				assert.Equal(t, kind, manifests[i].Kind)
			}
		})
	}
}

func TestParseFile_DocIndexIsAssigned(t *testing.T) {
	input := `apiVersion: v1
kind: Pod
metadata:
  name: first
---
apiVersion: v1
kind: Pod
metadata:
  name: second
`
	manifests, err := ParseFile(strings.NewReader(input))
	require.NoError(t, err)
	require.Len(t, manifests, 2)
	assert.Equal(t, 0, manifests[0].DocIndex)
	assert.Equal(t, 1, manifests[1].DocIndex)
}

func deploymentManifest(containers ...map[string]any) Manifest {
	return Manifest{
		Kind:     "Deployment",
		Metadata: Metadata{Name: "dep", Namespace: "default"},
		Spec: map[string]any{
			"template": map[string]any{
				"spec": map[string]any{
					"containers": toAnySlice(containers),
				},
			},
		},
	}
}

func podManifest(containers ...map[string]any) Manifest {
	return Manifest{
		Kind:     "Pod",
		Metadata: Metadata{Name: "pod", Namespace: "default"},
		Spec: map[string]any{
			"containers": toAnySlice(containers),
		},
	}
}

func toAnySlice(items []map[string]any) []any {
	out := make([]any, len(items))
	for i, item := range items {
		out[i] = item
	}
	return out
}

func containerSpec(name, image string, resources map[string]any) map[string]any {
	c := map[string]any{"name": name, "image": image}
	if resources != nil {
		c["resources"] = resources
	}
	return c
}

func TestExtractPodSpec(t *testing.T) {
	limitsAndRequests := map[string]any{
		"limits":   map[string]any{"cpu": "500m", "memory": "256Mi"},
		"requests": map[string]any{"cpu": "100m", "memory": "128Mi"},
	}

	tests := []struct {
		name       string
		manifest   Manifest
		wantHasPod bool
		wantNames  []string
	}{
		{
			name:       "Pod kind — containers at spec root",
			manifest:   podManifest(containerSpec("app", "nginx:latest", limitsAndRequests)),
			wantHasPod: true,
			wantNames:  []string{"app"},
		},
		{
			name:       "Deployment kind — containers under template.spec",
			manifest:   deploymentManifest(containerSpec("web", "nginx:latest", limitsAndRequests)),
			wantHasPod: true,
			wantNames:  []string{"web"},
		},
		{
			name: "StatefulSet kind",
			manifest: Manifest{
				Kind: "StatefulSet",
				Spec: map[string]any{
					"template": map[string]any{
						"spec": map[string]any{
							"containers": toAnySlice([]map[string]any{
								containerSpec("db", "postgres:14", limitsAndRequests),
							}),
						},
					},
				},
			},
			wantHasPod: true,
			wantNames:  []string{"db"},
		},
		{
			name: "CronJob kind — containers under jobTemplate.spec.template.spec",
			manifest: Manifest{
				Kind: "CronJob",
				Spec: map[string]any{
					"jobTemplate": map[string]any{
						"spec": map[string]any{
							"template": map[string]any{
								"spec": map[string]any{
									"containers": toAnySlice([]map[string]any{
										containerSpec("batch", "busybox:1.36", limitsAndRequests),
									}),
								},
							},
						},
					},
				},
			},
			wantHasPod: true,
			wantNames:  []string{"batch"},
		},
		{
			name: "ConfigMap — no pod spec",
			manifest: Manifest{
				Kind: "ConfigMap",
				Spec: map[string]any{"data": map[string]any{"key": "value"}},
			},
			wantHasPod: false,
		},
		{
			name:       "nil spec returns false",
			manifest:   Manifest{Kind: "Deployment", Spec: nil},
			wantHasPod: false,
		},
		{
			name: "multiple containers extracted",
			manifest: Manifest{
				Kind: "Pod",
				Spec: map[string]any{
					"containers": toAnySlice([]map[string]any{
						containerSpec("sidecar", "envoy:v1", limitsAndRequests),
						containerSpec("app", "myapp:v2", limitsAndRequests),
					}),
				},
			},
			wantHasPod: true,
			wantNames:  []string{"sidecar", "app"},
		},
		{
			name: "container resources parsed correctly",
			manifest: Manifest{
				Kind: "Pod",
				Spec: map[string]any{
					"containers": toAnySlice([]map[string]any{
						containerSpec("app", "nginx:latest", limitsAndRequests),
					}),
				},
			},
			wantHasPod: true,
			wantNames:  []string{"app"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pod, hasPod := ExtractPodSpec(&tc.manifest)

			assert.Equal(t, tc.wantHasPod, hasPod)
			if !tc.wantHasPod {
				assert.Nil(t, pod)
				return
			}
			require.NotNil(t, pod)
			names := make([]string, len(pod.Containers))
			for i, c := range pod.Containers {
				names[i] = c.Name
			}
			assert.Equal(t, tc.wantNames, names)
		})
	}
}

func TestExtractPodSpec_ResourceFields(t *testing.T) {
	m := Manifest{
		Kind: "Pod",
		Spec: map[string]any{
			"containers": []any{
				map[string]any{
					"name":  "app",
					"image": "nginx:latest",
					"resources": map[string]any{
						"limits":   map[string]any{"cpu": "500m", "memory": "256Mi"},
						"requests": map[string]any{"cpu": "100m", "memory": "128Mi"},
					},
				},
			},
		},
	}

	pod, hasPod := ExtractPodSpec(&m)
	require.True(t, hasPod)
	require.Len(t, pod.Containers, 1)

	c := pod.Containers[0]
	assert.Equal(t, "app", c.Name)
	assert.Equal(t, "nginx:latest", c.Image)
	assert.Equal(t, "500m", c.Limits["cpu"])
	assert.Equal(t, "100m", c.Requests["cpu"])
}
