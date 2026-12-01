package main

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/panascais-docker/toolkit"
)

func TestBuilderImages(t *testing.T) {
	alpine, debian, docker := "sha256:"+strings.Repeat("a", 64), "sha256:"+strings.Repeat("b", 64), "sha256:"+strings.Repeat("c", 64)
	builders := toolkit.Configuration{"alpine:3.24": alpine, "debian:trixie-slim": debian, "docker:29-cli": docker}

	for _, testCase := range []struct {
		variant  variant
		expected map[string]string
	}{
		{variants[0], map[string]string{
			"ALPINE_IMAGE": library + "alpine:3.24@" + alpine,
			"DOCKER_IMAGE": library + "docker:29-cli@" + docker,
		}},
		{variants[1], map[string]string{
			"DEBIAN_IMAGE": library + "debian:trixie-slim@" + debian,
			"DOCKER_IMAGE": library + "docker:29-cli@" + docker,
		}},
	} {
		actual, err := builderImages(builders, testCase.variant)
		if err != nil {
			t.Fatal(err)
		}

		if !maps.Equal(actual, testCase.expected) {
			t.Errorf("builderImages(%s) = %v, expected %v", testCase.variant.name, actual, testCase.expected)
		}
	}
}

func TestToolArguments(t *testing.T) {
	gnu, musl, static := "sha256:"+strings.Repeat("a", 64), "sha256:"+strings.Repeat("b", 64), "sha256:"+strings.Repeat("c", 64)
	tools := map[string]toolkit.Configuration{
		"bun-gnu":  {"version": "1.4.5", "amd64": gnu, "arm64": gnu},
		"bun-musl": {"version": "1.4.5", "amd64": musl, "arm64": musl},
		"flyctl":   {"version": "0.5.21", "amd64": static, "arm64": static},
	}

	for _, testCase := range []struct {
		variant variant
		digest  string
	}{
		{variants[0], musl},
		{variants[1], gnu},
	} {
		actual, err := toolArguments(tools, testCase.variant)
		if err != nil {
			t.Fatal(err)
		}

		expected := map[string]string{
			"BUN_VERSION": "1.4.5", "BUN_SHA256_AMD64": testCase.digest, "BUN_SHA256_ARM64": testCase.digest,
			"FLYCTL_VERSION": "0.5.21", "FLYCTL_SHA256_AMD64": static, "FLYCTL_SHA256_ARM64": static,
		}
		if !maps.Equal(actual, expected) {
			t.Errorf("toolArguments(%s) = %v, expected %v", testCase.variant.name, actual, expected)
		}
	}

	if _, err := toolArguments(map[string]toolkit.Configuration{"flyctl": {"version": "0.5.21", "amd64": static}}, variants[0]); err == nil {
		t.Error("toolArguments accepted a tool without an arm64 digest")
	}
}

func TestResolveNames(t *testing.T) {
	aliases := toolkit.Configuration{"latest": "26", "lts": "26"}

	for _, testCase := range []struct {
		line, version, variant string
		expected               []string
	}{
		{"26", "26.13.0", "alpine", []string{
			"26", "26.13", "26.13.0", "latest", "lts",
			"26-alpine", "26.13-alpine", "26.13.0-alpine", "alpine", "latest-alpine", "lts-alpine",
		}},
		{"26", "26.13.0", "debian", []string{"26-debian", "26.13-debian", "26.13.0-debian", "debian", "latest-debian", "lts-debian"}},
		{"24", "24.22.2", "alpine", []string{"24", "24.22", "24.22.2", "24-alpine", "24.22-alpine", "24.22.2-alpine"}},
		{"24", "24.22.2", "debian", []string{"24-debian", "24.22-debian", "24.22.2-debian"}},
	} {
		actual := resolveNames(testCase.line, testCase.version, testCase.variant, aliases)
		if !slices.Equal(actual, testCase.expected) {
			t.Errorf("resolveNames(%s-%s) = %q, expected %q", testCase.line, testCase.variant, actual, testCase.expected)
		}
	}
}

func TestStaleTargets(t *testing.T) {
	expected := toolkit.Configuration{"24-alpine": "sha256:a", "26-alpine": "sha256:b", "26-debian": "sha256:c"}

	for _, testCase := range []struct {
		name      string
		published toolkit.Configuration
		force     bool
		targets   []string
	}{
		{"current", expected, false, []string{}},
		{"force", expected, true, []string{"26-debian", "26-alpine", "24-alpine"}},
		{"missing", toolkit.Configuration{"24-alpine": "sha256:a", "26-alpine": "sha256:b"}, false, []string{"26-debian"}},
		{"stale", toolkit.Configuration{"24-alpine": "sha256:x", "26-alpine": "sha256:b", "26-debian": "sha256:c"}, false, []string{"24-alpine"}},
	} {
		if targets := staleTargets(expected, testCase.published, testCase.force); !slices.Equal(targets, testCase.targets) {
			t.Errorf("staleTargets(%s) = %v, expected %v", testCase.name, targets, testCase.targets)
		}
	}
}
