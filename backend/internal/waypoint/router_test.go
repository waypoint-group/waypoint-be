package waypoint

import (
	"os"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestRoutesMatchOpenAPI(t *testing.T) {
	data, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}

	var spec struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}

	expected := map[string]bool{}
	for path, methods := range spec.Paths {
		for method := range methods {
			expected[strings.ToUpper(method)+" "+path] = true
		}
	}

	router := newRouter(nil, &Services{}, &Config{})
	for _, route := range router.Routes() {
		parts := strings.Split(route.Path, "/")
		for i, part := range parts {
			if strings.HasPrefix(part, ":") {
				parts[i] = "{" + part[1:] + "}"
			}
		}
		key := route.Method + " " + strings.Join(parts, "/")
		if !expected[key] {
			t.Errorf("undocumented route: %s", key)
		}
		delete(expected, key)
	}
	for key := range expected {
		t.Errorf("missing route: %s", key)
	}
}
