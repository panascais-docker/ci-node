package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/go-containerregistry/pkg/crane"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/panascais-docker/toolkit"
	"github.com/spf13/cobra"
)

const nodeConfiguration = "https://raw.githubusercontent.com/panascais-docker/node/master/configuration"

var (
	architectures = []string{"amd64", "arm64"}
	bunPlatforms  = map[string]string{"amd64": "x64", "arm64": "aarch64"}
	nubPlatforms  = map[string]string{"amd64": "x64", "arm64": "arm64"}
	tools         = []tool{
		{name: "bun-gnu", repository: "oven-sh/bun", release: regexp.MustCompile(`^bun-v(1\.\d+\.\d+)$`), asset: "bun-linux-%[2]s.zip", platforms: bunPlatforms},
		{name: "bun-musl", repository: "oven-sh/bun", release: regexp.MustCompile(`^bun-v(1\.\d+\.\d+)$`), asset: "bun-linux-%[2]s-musl.zip", platforms: bunPlatforms},
		{name: "deno", repository: "denoland/deno", release: regexp.MustCompile(`^v(2\.\d+\.\d+)$`), asset: "deno-%[2]s-unknown-linux-gnu.zip", platforms: map[string]string{"amd64": "x86_64", "arm64": "aarch64"}},
		{name: "flyctl", repository: "superfly/flyctl", release: regexp.MustCompile(`^v(0\.\d+\.\d+)$`), asset: "flyctl_%s_Linux_%s.tar.gz", platforms: map[string]string{"amd64": "x86_64", "arm64": "arm64"}},
		{name: "nub-gnu", repository: "nubjs/nub", release: regexp.MustCompile(`^v(0\.\d+\.\d+)$`), asset: "nub-linux-%[2]s.tar.gz", platforms: nubPlatforms},
		{name: "nub-musl", repository: "nubjs/nub", release: regexp.MustCompile(`^v(0\.\d+\.\d+)$`), asset: "nub-linux-%[2]s-musl.tar.gz", platforms: nubPlatforms},
	}
)

type tool struct {
	name       string
	repository string
	release    *regexp.Regexp
	asset      string
	platforms  map[string]string
}

type githubRelease struct {
	TagName    string        `json:"tag_name"`
	Draft      bool          `json:"draft"`
	Prerelease bool          `json:"prerelease"`
	Assets     []githubAsset `json:"assets"`
}

type githubAsset struct {
	Name   string `json:"name"`
	Digest string `json:"digest"`
}

func updateCommand() *cobra.Command {
	var node string

	command := &cobra.Command{
		Use:   "update",
		Short: "Pin the published node image digest per variant and the version and pnpm major per line from the node repository",
		Args:  cobra.NoArgs,
		RunE:  func(command *cobra.Command, _ []string) error { return update(command.Context(), node) },
	}
	command.Flags().StringVar(&node, "node", nodeConfiguration, "URL or local directory of the node repository configuration")

	return command
}

func update(ctx context.Context, node string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	lines, err := readLines()
	if err != nil {
		return err
	}

	before, err := readPins()
	if err != nil {
		return err
	}

	upstream := map[string]toolkit.Configuration{}
	for _, file := range []string{"aliases.json", "pnpm.json", "versions.json"} {
		if upstream[file], err = readUpstream(ctx, node, file); err != nil {
			return err
		}
	}

	after := pins{aliases: toolkit.Configuration{}, builders: toolkit.Configuration{}, digests: toolkit.Configuration{}, pnpm: toolkit.Configuration{}, tools: map[string]toolkit.Configuration{}, versions: toolkit.Configuration{}}
	for _, line := range lines {
		version, digests, pnpm := before.versions[line], toolkit.Configuration{}, before.pnpm[line]
		for _, variant := range variants {
			digests[line+"-"+variant.name] = before.digests[line+"-"+variant.name]
		}

		if candidate := upstream["versions.json"][line]; candidate != "" {
			resolved, err := fetchVariantDigests(ctx, line, candidate, version, before.digests)
			if err != nil {
				return err
			}

			if resolved != nil {
				version, digests, pnpm = candidate, resolved, cmp.Or(upstream["pnpm.json"][line], pnpm)
			}
		}

		if version == "" || pnpm == "" || slices.Contains(slices.Collect(maps.Values(digests)), "") {
			return fmt.Errorf("no published node image found for line %s", line)
		}

		after.versions[line], after.pnpm[line] = version, pnpm
		maps.Copy(after.digests, digests)
	}

	for alias, line := range upstream["aliases.json"] {
		if slices.Contains(lines, line) {
			after.aliases[alias] = line
		}
	}

	for image, pinned := range before.builders {
		name, tag, _ := strings.Cut(image, ":")

		digest, err := fetchDigest(ctx, library+name, tag, pinned)
		if err != nil {
			return err
		}

		after.builders[image] = cmp.Or(digest, pinned)
	}

	releases := map[string][]githubRelease{}
	for _, tool := range tools {
		if releases[tool.repository] == nil {
			if releases[tool.repository], err = fetchReleases(ctx, tool.repository); err != nil {
				return err
			}
		}

		if after.tools[tool.name], err = tool.pin(releases[tool.repository]); err != nil {
			return err
		}
	}

	return writePins(before, after)
}

func readUpstream(ctx context.Context, node, file string) (toolkit.Configuration, error) {
	if !strings.HasPrefix(node, "https://") {
		return toolkit.ReadConfiguration[string](filepath.Join(node, file))
	}

	content, err := fetch(ctx, node+"/"+file, nil)
	if err != nil {
		return nil, err
	}

	var value toolkit.Configuration
	if err := json.Unmarshal(content, &value); err != nil {
		return nil, fmt.Errorf("parsing %s/%s: %w", node, file, err)
	}

	return value, nil
}

func fetchReleases(ctx context.Context, repository string) ([]githubRelease, error) {
	content, err := fetch(ctx, "https://api.github.com/repos/"+repository+"/releases", githubHeaders())
	if err != nil {
		return nil, err
	}

	var releases []githubRelease
	if err := json.Unmarshal(content, &releases); err != nil {
		return nil, fmt.Errorf("parsing %s releases: %w", repository, err)
	}

	return releases, nil
}

func (tool tool) pin(releases []githubRelease) (map[string]string, error) {
	for _, release := range releases {
		match := tool.release.FindStringSubmatch(release.TagName)
		if match == nil || release.Draft || release.Prerelease {
			continue
		}

		pin := map[string]string{"version": match[1]}
		for _, architecture := range architectures {
			asset := fmt.Sprintf(tool.asset, match[1], tool.platforms[architecture])
			index := slices.IndexFunc(release.Assets, func(candidate githubAsset) bool { return candidate.Name == asset })
			if index < 0 || !toolkit.DigestPattern.MatchString(release.Assets[index].Digest) {
				return nil, fmt.Errorf("%s %s has no %s with a sha256 digest", tool.name, match[1], asset)
			}

			pin[architecture] = release.Assets[index].Digest
		}

		return pin, nil
	}

	return nil, fmt.Errorf("no %s release found in %s", tool.name, tool.repository)
}

func githubHeaders() map[string]string {
	headers := map[string]string{"Accept": "application/vnd.github+json"}
	if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		headers["Authorization"] = "Bearer " + token
	}

	return headers
}

func fetch(ctx context.Context, url string, headers map[string]string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	for key, value := range headers {
		request.Header.Set(key, value)
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching %s: %s", url, response.Status)
	}

	return io.ReadAll(response.Body)
}

// fetchVariantDigests resolves a release's image digest for every variant, or nil while one is unpublished.
func fetchVariantDigests(ctx context.Context, line, candidate, version string, digests toolkit.Configuration) (toolkit.Configuration, error) {
	resolved := toolkit.Configuration{}
	for _, variant := range variants {
		key, pinned := line+"-"+variant.name, ""
		if candidate == version {
			pinned = digests[key]
		}

		digest, err := fetchDigest(ctx, repository, candidate+"-"+variant.upstream, pinned)
		if err != nil || digest == "" {
			return nil, err
		}

		resolved[key] = digest
	}

	return resolved, nil
}

func fetchDigest(ctx context.Context, image, tag, pinned string) (string, error) {
	head, err := crane.Head(image+":"+tag, crane.WithContext(ctx))
	if toolkit.Missing(err) {
		return "", nil
	}

	if err != nil || head.Digest.String() == pinned {
		return pinned, err
	}

	manifest, err := crane.Manifest(image+"@"+head.Digest.String(), crane.WithContext(ctx))
	if err != nil {
		return "", err
	}

	index, err := v1.ParseIndexManifest(bytes.NewReader(manifest))
	if err != nil {
		return "", err
	}

	for _, architecture := range architectures {
		if !slices.ContainsFunc(index.Manifests, func(entry v1.Descriptor) bool {
			return entry.Platform != nil && entry.Platform.Architecture == architecture
		}) {
			return "", nil
		}
	}

	return head.Digest.String(), nil
}
