package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// The service refuses to start when a required setting is missing or blank.
// This contract test keeps the Deployment honest about that on every build:
// a config change that adds a required key without wiring it into the
// manifests fails here, not as a crash-looping pod after deploy.
func TestManifestsProvideEveryRequiredSetting(t *testing.T) {
	root := filepath.Join("..", "..", "..", "..", "kubernetes", "applications", "auth-service")

	var cm struct {
		Data map[string]string `yaml:"data"`
	}
	readYAML(t, filepath.Join(root, "configmap.yaml"), &cm)

	var dep struct {
		Spec struct {
			Template struct {
				Spec struct {
					Containers []struct {
						Name string `yaml:"name"`
						Env  []struct {
							Name      string `yaml:"name"`
							Value     *string
							ValueFrom *struct {
								SecretKeyRef *struct {
									Optional bool `yaml:"optional"`
								} `yaml:"secretKeyRef"`
							} `yaml:"valueFrom"`
						} `yaml:"env"`
					} `yaml:"containers"`
				} `yaml:"spec"`
			} `yaml:"template"`
		} `yaml:"spec"`
	}
	readYAML(t, filepath.Join(root, "deployment.yaml"), &dep)

	type source struct {
		fromConfigMap, optionalSecret bool
		value                         string
	}
	provided := map[string]source{}
	for k, v := range cm.Data {
		provided[k] = source{fromConfigMap: true, value: v}
	}
	found := false
	for _, c := range dep.Spec.Template.Spec.Containers {
		if c.Name != "auth-service" {
			continue
		}
		found = true
		for _, e := range c.Env {
			s := source{value: "set"}
			if e.Value != nil {
				s.value = *e.Value
			}
			if e.ValueFrom != nil && e.ValueFrom.SecretKeyRef != nil {
				s.optionalSecret = e.ValueFrom.SecretKeyRef.Optional
			}
			provided[e.Name] = s
		}
	}
	if !found {
		t.Fatal("deployment.yaml has no auth-service container")
	}

	typ := reflect.TypeOf(Config{})
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if f.Tag.Get("required") != "true" {
			continue
		}
		key := f.Tag.Get("envconfig")
		s, ok := provided[key]
		switch {
		case !ok:
			t.Errorf("required %s is not provided by the ConfigMap or the Deployment", key)
		case s.optionalSecret:
			t.Errorf("required %s comes from a secretKeyRef marked optional", key)
		case strings.TrimSpace(s.value) == "":
			t.Errorf("required %s is blank in the manifests", key)
		}
	}
}

func readYAML(t *testing.T, path string, v any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal(b, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

// The migrate init container and the server ship in one image, so both
// must run the same build: a digest bump that updated only one would run
// new migrations against old code (or the reverse). Both must also be
// pinned by digest, never by tag, and never the all-zero placeholder.
func TestDeploymentImagesPinnedAndIdentical(t *testing.T) {
	var dep struct {
		Spec struct {
			Template struct {
				Spec struct {
					InitContainers []struct {
						Name  string `yaml:"name"`
						Image string `yaml:"image"`
					} `yaml:"initContainers"`
					Containers []struct {
						Name  string `yaml:"name"`
						Image string `yaml:"image"`
					} `yaml:"containers"`
				} `yaml:"spec"`
			} `yaml:"template"`
		} `yaml:"spec"`
	}
	readYAML(t, filepath.Join("..", "..", "..", "..", "kubernetes", "applications", "auth-service", "deployment.yaml"), &dep)

	images := map[string]string{}
	for _, c := range dep.Spec.Template.Spec.InitContainers {
		images["init/"+c.Name] = c.Image
	}
	for _, c := range dep.Spec.Template.Spec.Containers {
		images[c.Name] = c.Image
	}
	migrate, server := images["init/migrate"], images["auth-service"]
	if migrate == "" || server == "" {
		t.Fatalf("expected init container migrate and container auth-service, got %v", images)
	}
	if migrate != server {
		t.Errorf("migrate runs %s but auth-service runs %s -- both must be the same build", migrate, server)
	}
	for name, img := range images {
		i := strings.LastIndex(img, "@sha256:")
		if i < 0 || len(img)-(i+len("@sha256:")) != 64 {
			t.Errorf("%s image %q is not pinned by a sha256 digest", name, img)
			continue
		}
		if strings.Trim(img[i+len("@sha256:"):], "0") == "" {
			t.Errorf("%s image still carries the all-zero placeholder digest", name)
		}
	}
}
