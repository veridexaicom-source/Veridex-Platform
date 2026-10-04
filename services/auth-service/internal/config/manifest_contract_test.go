package config

import (
	"io"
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

// Two replicas must never share a node: one node loss would stop the service.
// ScheduleAnyway only prefers it (both replicas shared a node, unit 51), so the
// rule must be a hard one, keyed by node, counting only the current revision's
// pods (matchLabelKeys) so a rollout's outgoing ReplicaSet cannot block it.
func TestDeploymentNeverPlacesTwoReplicasOnOneNode(t *testing.T) {
	var dep struct {
		Spec struct {
			Template struct {
				Spec struct {
					Spread []struct {
						MaxSkew           int      `yaml:"maxSkew"`
						TopologyKey       string   `yaml:"topologyKey"`
						WhenUnsatisfiable string   `yaml:"whenUnsatisfiable"`
						MatchLabelKeys    []string `yaml:"matchLabelKeys"`
						LabelSelector     struct {
							MatchLabels map[string]string `yaml:"matchLabels"`
						} `yaml:"labelSelector"`
					} `yaml:"topologySpreadConstraints"`
				} `yaml:"spec"`
			} `yaml:"template"`
		} `yaml:"spec"`
	}
	readYAML(t, filepath.Join("..", "..", "..", "..", "kubernetes", "applications", "auth-service", "deployment.yaml"), &dep)

	spread := dep.Spec.Template.Spec.Spread
	if len(spread) != 1 {
		t.Fatalf("want exactly one topologySpreadConstraint, got %d", len(spread))
	}
	c := spread[0]
	if c.MaxSkew != 1 || c.TopologyKey != "kubernetes.io/hostname" {
		t.Errorf("spread must be maxSkew 1 over kubernetes.io/hostname, got %d over %q", c.MaxSkew, c.TopologyKey)
	}
	if c.WhenUnsatisfiable != "DoNotSchedule" {
		t.Errorf("whenUnsatisfiable is %q; a preference lets both replicas share a node, want DoNotSchedule", c.WhenUnsatisfiable)
	}
	if len(c.MatchLabelKeys) != 1 || c.MatchLabelKeys[0] != "pod-template-hash" {
		t.Errorf("matchLabelKeys is %v; without pod-template-hash the outgoing ReplicaSet skews a rollout", c.MatchLabelKeys)
	}
	if c.LabelSelector.MatchLabels["app.kubernetes.io/name"] != "auth-service" {
		t.Errorf("the spread selector does not match the auth-service pods: %v", c.LabelSelector.MatchLabels)
	}
}

// The audit WORM jobs run cmd/auditworm from the auth-service image; they
// must run the Deployment's exact build, or an image bump would leave them
// anchoring or verifying with other code than the service's.
func TestCronJobImagesMatchTheDeployment(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "..", "kubernetes", "applications", "auth-service")
	var dep struct {
		Spec struct {
			Template struct {
				Spec struct {
					Containers []struct {
						Name  string `yaml:"name"`
						Image string `yaml:"image"`
					} `yaml:"containers"`
				} `yaml:"spec"`
			} `yaml:"template"`
		} `yaml:"spec"`
	}
	readYAML(t, filepath.Join(dir, "deployment.yaml"), &dep)
	var server string
	for _, c := range dep.Spec.Template.Spec.Containers {
		if c.Name == "auth-service" {
			server = c.Image
		}
	}
	repo := server[:strings.LastIndex(server, "@")]

	// The image is a private package: a pod running it must get the
	// ghcr-pull Secret from its ServiceAccount or its own spec, or the pull
	// fails with 401 (the first anchor runs on 2026-09-29 did).
	pullers := map[string]bool{}
	sb, err := os.ReadFile(filepath.Join(dir, "serviceaccount.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	sdec := yaml.NewDecoder(strings.NewReader(string(sb)))
	for {
		var sa struct {
			Kind     string `yaml:"kind"`
			Metadata struct {
				Name string `yaml:"name"`
			} `yaml:"metadata"`
			ImagePullSecrets []struct {
				Name string `yaml:"name"`
			} `yaml:"imagePullSecrets"`
		}
		if err := sdec.Decode(&sa); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		for _, s := range sa.ImagePullSecrets {
			if sa.Kind == "ServiceAccount" && s.Name == "ghcr-pull" {
				pullers[sa.Metadata.Name] = true
			}
		}
	}

	b, err := os.ReadFile(filepath.Join(dir, "audit-worm-cronjobs.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	dec := yaml.NewDecoder(strings.NewReader(string(b)))
	jobs := 0
	for {
		var cj struct {
			Kind     string `yaml:"kind"`
			Metadata struct {
				Name string `yaml:"name"`
			} `yaml:"metadata"`
			Spec struct {
				JobTemplate struct {
					Spec struct {
						Template struct {
							Spec struct {
								ServiceAccountName string `yaml:"serviceAccountName"`
								ImagePullSecrets   []struct {
									Name string `yaml:"name"`
								} `yaml:"imagePullSecrets"`
								Containers []struct {
									Image string `yaml:"image"`
								} `yaml:"containers"`
							} `yaml:"spec"`
						} `yaml:"template"`
					} `yaml:"spec"`
				} `yaml:"jobTemplate"`
			} `yaml:"spec"`
		}
		if err := dec.Decode(&cj); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		if cj.Kind != "CronJob" {
			continue
		}
		jobs++
		pod := cj.Spec.JobTemplate.Spec.Template.Spec
		canPull := pullers[pod.ServiceAccountName]
		for _, s := range pod.ImagePullSecrets {
			canPull = canPull || s.Name == "ghcr-pull"
		}
		for _, c := range pod.Containers {
			if strings.HasPrefix(c.Image, repo+"@") && c.Image != server {
				t.Errorf("CronJob %s runs %s but the Deployment runs %s -- bump them together", cj.Metadata.Name, c.Image, server)
			}
			if strings.HasPrefix(c.Image, repo+"@") && !canPull {
				t.Errorf("CronJob %s runs the private image but neither its ServiceAccount %q nor its pod spec lists imagePullSecrets ghcr-pull", cj.Metadata.Name, pod.ServiceAccountName)
			}
		}
	}
	if jobs != 2 {
		t.Fatalf("found %d CronJobs in audit-worm-cronjobs.yaml, want 2", jobs)
	}
}
