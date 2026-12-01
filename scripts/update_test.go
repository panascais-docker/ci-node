package main

import (
	"maps"
	"strings"
	"testing"
)

func TestToolPin(t *testing.T) {
	digest := func(character string) string { return "sha256:" + strings.Repeat(character, 64) }

	for _, testCase := range []struct {
		tool     tool
		releases []githubRelease
		expected map[string]string
	}{
		{tools[1], []githubRelease{
			{TagName: "bun-v1.5.0", Prerelease: true},
			{TagName: "bun-v1.4.5", Assets: []githubAsset{
				{Name: "bun-linux-x64.zip", Digest: digest("0")},
				{Name: "bun-linux-x64-musl.zip", Digest: digest("a")},
				{Name: "bun-linux-aarch64-musl.zip", Digest: digest("b")},
			}},
		}, map[string]string{"version": "1.4.5", "amd64": digest("a"), "arm64": digest("b")}},
		{tools[3], []githubRelease{
			{TagName: "v1.0.0", Assets: []githubAsset{{Name: "flyctl_1.0.0_Linux_x86_64.tar.gz", Digest: digest("0")}}},
			{TagName: "v0.5.21", Assets: []githubAsset{
				{Name: "flyctl_0.5.21_Linux_x86_64.tar.gz", Digest: digest("a")},
				{Name: "flyctl_0.5.21_Linux_arm64.tar.gz", Digest: digest("b")},
			}},
		}, map[string]string{"version": "0.5.21", "amd64": digest("a"), "arm64": digest("b")}},
	} {
		pin, err := testCase.tool.pin(testCase.releases)
		if err != nil {
			t.Fatal(err)
		}

		if !maps.Equal(pin, testCase.expected) {
			t.Errorf("%s pin = %v, expected %v", testCase.tool.name, pin, testCase.expected)
		}
	}

	if _, err := tools[1].pin([]githubRelease{{TagName: "bun-v1.4.5", Assets: []githubAsset{{Name: "bun-linux-x64-musl.zip", Digest: digest("a")}}}}); err == nil {
		t.Error("bun-musl pinned a release without an arm64 asset")
	}
}
