// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The files that describe tix to MCP registries and agent clients. Each is
// read by a program somebody else wrote, so each is held to what that program
// needs rather than left to be found wrong after a release.
const (
	serverJSON      = "server.json"
	pluginDir       = "integrations/claude-code/tix"
	pluginManifest  = pluginDir + "/.claude-plugin/plugin.json"
	pluginMCP       = pluginDir + "/.mcp.json"
	marketplaceJSON = ".claude-plugin/marketplace.json"
	geminiManifest  = "gemini-extension.json"
	glamaJSON       = "glama.json"
	registryName    = "io.github.Heliopsy/tix"
	imageRepository = "ghcr.io/heliopsy/tix"
)

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

func releasedVersion(t *testing.T) string {
	t.Helper()
	var manifest map[string]string
	readJSON(t, ".release-please-manifest.json", &manifest)
	if manifest["."] == "" {
		t.Fatal(".release-please-manifest.json names no version for the root package")
	}
	return manifest["."]
}

type registryServer struct {
	Schema      string `json:"$schema"`
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Version     string `json:"version"`
	WebsiteURL  string `json:"websiteUrl"`
	Repository  struct {
		URL    string `json:"url"`
		Source string `json:"source"`
	} `json:"repository"`
	Packages []struct {
		RegistryType string `json:"registryType"`
		Identifier   string `json:"identifier"`
		Transport    struct {
			Type string `json:"type"`
		} `json:"transport"`
		PackageArguments []struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		} `json:"packageArguments"`
		EnvironmentVariables []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			IsRequired  bool   `json:"isRequired"`
			IsSecret    bool   `json:"isSecret"`
		} `json:"environmentVariables"`
	} `json:"packages"`
}

// TestServerJSONDescribesTheReleasedImage holds server.json to what the MCP
// Registry checks on publish: the name is the GitHub owner's exact case, the
// description fits, and the one package is the image run as `tix mcp`, whose
// label names the same server. The release job pins the tag to the version
// it publishes, so the tag here only has to name the image.
func TestServerJSONDescribesTheReleasedImage(t *testing.T) {
	var s registryServer
	readJSON(t, serverJSON, &s)
	if s.Name != registryName {
		t.Errorf("server.json names %q, want %q: the registry compares the owner's case exactly", s.Name, registryName)
	}
	if n := len(s.Description); n == 0 || n > 100 {
		t.Errorf("server.json description is %d characters, the registry takes 1 to 100", n)
	}
	if s.Version != releasedVersion(t) {
		t.Errorf("server.json is version %q, the release manifest says %q", s.Version, releasedVersion(t))
	}
	if len(s.Packages) != 1 {
		t.Fatalf("server.json lists %d packages, want the one image", len(s.Packages))
	}
	p := s.Packages[0]
	if p.RegistryType != "oci" || !strings.HasPrefix(p.Identifier, imageRepository+":") || p.Transport.Type != "stdio" {
		t.Errorf("the package is %s %s over %s, want oci %s:VERSION over stdio", p.RegistryType, p.Identifier, p.Transport.Type, imageRepository)
	}
	if len(p.PackageArguments) != 1 || p.PackageArguments[0].Value != "mcp" {
		t.Errorf("the package runs the image with %+v, want the one argument mcp", p.PackageArguments)
	}
	containerfile, err := os.ReadFile("Containerfile")
	if err != nil {
		t.Fatal(err)
	}
	var label string
	if m := regexp.MustCompile(`io\.modelcontextprotocol\.server\.name="([^"]*)"`).FindSubmatch(containerfile); m != nil {
		label = string(m[1])
	}
	if label != s.Name {
		t.Errorf("the image's io.modelcontextprotocol.server.name label is %q, want %q: the registry refuses an image whose label names another server", label, s.Name)
	}
}

// TestManifestsFollowTheRelease fails when a manifest that carries a version
// is not one release-please bumps, so a release would ship it naming the last.
func TestManifestsFollowTheRelease(t *testing.T) {
	var config struct {
		Packages map[string]struct {
			ExtraFiles []struct {
				Type     string `json:"type"`
				Path     string `json:"path"`
				JSONPath string `json:"jsonpath"`
			} `json:"extra-files"`
		} `json:"packages"`
	}
	raw, err := os.ReadFile("release-please-config.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &config); err != nil {
		t.Fatal(err)
	}
	bumped := map[string]bool{}
	for _, f := range config.Packages["."].ExtraFiles {
		if f.Type == "json" && f.JSONPath == "$.version" {
			bumped[f.Path] = true
		}
	}
	want := releasedVersion(t)
	for _, path := range []string{serverJSON, pluginManifest, geminiManifest} {
		if !bumped[path] {
			t.Errorf("release-please does not bump %s: add it to extra-files with jsonpath $.version", path)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Error(err)
			continue
		}
		var v struct {
			Version string `json:"version"`
		}
		if err := json.Unmarshal(raw, &v); err != nil || v.Version != want {
			t.Errorf("%s is version %q, the release manifest says %q (%v)", path, v.Version, want, err)
		}
	}
}

// semver is the version release-please's generic updater rewrites: the first
// match on a line marked x-release-please-version or inside an
// x-release-please-start-version block.
var semver = regexp.MustCompile(`\d+\.\d+\.\d+(-[\w.]+)?(\+[-\w.]+)?`)

// TestDocsNameTheReleasedImage fails when a document names a release of the
// image that release-please will not move at the next release: a file it does
// not list as a generic extra-file, a reference on an unmarked line, or a
// marked line whose first version is something else, such as the 127.0.0 of a
// bind address, which release-please would rewrite instead.
func TestDocsNameTheReleasedImage(t *testing.T) {
	var config struct {
		Packages map[string]struct {
			ExtraFiles []struct {
				Type string `json:"type"`
				Path string `json:"path"`
			} `json:"extra-files"`
		} `json:"packages"`
	}
	cfg, err := os.ReadFile("release-please-config.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(cfg, &config); err != nil {
		t.Fatal(err)
	}
	generic := map[string]bool{}
	for _, f := range config.Packages["."].ExtraFiles {
		if f.Type == "generic" {
			generic[f.Path] = true
		}
	}

	// Documents whose image tag is an example of an older release on purpose.
	examples := map[string]string{
		"docs/api.md": "the release route's sample answer, a server on 0.58.0 told of 0.59.0",
	}
	paths := []string{"README.md"}
	docs, err := filepath.Glob("docs/*.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range docs {
		if examples[path] == "" {
			paths = append(paths, path)
		}
	}

	want := releasedVersion(t)
	ref := regexp.MustCompile(regexp.QuoteMeta(imageRepository) + `:(` + semver.String() + `)`)
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		block, refs := false, 0
		for i, line := range strings.Split(string(raw), "\n") {
			marked := block || strings.Contains(line, "x-release-please-version")
			if !strings.Contains(line, "x-release-please-version") {
				switch {
				case block && strings.Contains(line, "x-release-please-end"):
					block = false
				case !block && strings.Contains(line, "x-release-please-start-version"):
					block = true
				}
			}
			found := ref.FindAllStringSubmatchIndex(line, -1)
			refs += len(found)
			if marked && generic[path] {
				if first := semver.FindStringIndex(line); first != nil && (len(found) == 0 || first[0] != found[0][2]) {
					t.Errorf("%s:%d: release-please would rewrite %q, the first version on this marked line, rather than an image tag",
						path, i+1, line[first[0]:first[1]])
				}
			}
			for _, m := range found {
				switch got := line[m[2]:m[3]]; {
				case !generic[path]:
					t.Errorf("%s:%d names %s:%s, but release-please-config.json does not list %s as a generic extra-file",
						path, i+1, imageRepository, got, path)
				case !marked:
					t.Errorf("%s:%d names %s:%s on a line without an x-release-please-version marker, so no release moves it",
						path, i+1, imageRepository, got)
				case got != want:
					t.Errorf("%s:%d names %s:%s, the release manifest says %s", path, i+1, imageRepository, got, want)
				}
			}
			if len(found) > 1 && generic[path] {
				t.Errorf("%s:%d names the image %d times; release-please moves only the first", path, i+1, len(found))
			}
		}
		if generic[path] && refs == 0 {
			t.Errorf("release-please-config.json lists %s as a generic extra-file, but it names no release of %s", path, imageRepository)
		}
	}
}

// TestThePluginCarriesTheSkillsAsTheyAre fails when the plugin's copy of a
// skill differs from skills/, which is the copy every guard reads. The plugin
// has its own folder so installing it copies a few files rather than the
// repository; `just plugin-sync` refreshes the copy.
func TestThePluginCarriesTheSkillsAsTheyAre(t *testing.T) {
	files := func(root string) map[string][]byte {
		out := map[string][]byte{}
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			body, err := os.ReadFile(path)
			rel, _ := filepath.Rel(root, path)
			out[filepath.ToSlash(rel)] = body
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	source, copied := files("skills"), files(pluginDir+"/skills")
	for name, body := range source {
		if !bytes.Equal(copied[name], body) {
			t.Errorf("%s/skills/%s differs from skills/%s; run just plugin-sync", pluginDir, name, name)
		}
	}
	for name := range copied {
		if _, ok := source[name]; !ok {
			t.Errorf("%s/skills/%s is not in skills/; run just plugin-sync", pluginDir, name)
		}
	}
}

// TestThePluginIsListedAndStartsTixMCP holds the marketplace entry to the
// plugin's folder and name, and its MCP server to `tix mcp` with no settings
// of its own: the server reads the reader's tix context, or TIX_SERVER_URL
// and TIX_TOKEN where the client passes them through.
func TestThePluginIsListedAndStartsTixMCP(t *testing.T) {
	var plugin struct {
		Name        string   `json:"name"`
		Version     string   `json:"version"`
		Description string   `json:"description"`
		Author      any      `json:"author"`
		Homepage    string   `json:"homepage"`
		Repository  string   `json:"repository"`
		License     string   `json:"license"`
		Keywords    []string `json:"keywords"`
	}
	readJSON(t, pluginManifest, &plugin)
	var market struct {
		Name        string `json:"name"`
		Owner       any    `json:"owner"`
		Description string `json:"description"`
		Plugins     []struct {
			Name        string `json:"name"`
			Source      string `json:"source"`
			Description string `json:"description"`
			Category    string `json:"category"`
		} `json:"plugins"`
	}
	readJSON(t, marketplaceJSON, &market)
	if len(market.Plugins) != 1 || market.Plugins[0].Name != plugin.Name || market.Plugins[0].Source != "./"+pluginDir {
		t.Errorf("the marketplace lists %+v, want the one plugin %q from ./%s", market.Plugins, plugin.Name, pluginDir)
	}
	type server struct {
		Command string   `json:"command"`
		Args    []string `json:"args"`
	}
	var mcp struct {
		MCPServers map[string]server `json:"mcpServers"`
	}
	readJSON(t, pluginMCP, &mcp)
	var gemini struct {
		Name            string            `json:"name"`
		Version         string            `json:"version"`
		Description     string            `json:"description"`
		ContextFileName string            `json:"contextFileName"`
		MCPServers      map[string]server `json:"mcpServers"`
		Settings        []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			EnvVar      string `json:"envVar"`
			Sensitive   bool   `json:"sensitive"`
		} `json:"settings"`
	}
	readJSON(t, geminiManifest, &gemini)
	for path, servers := range map[string]map[string]server{pluginMCP: mcp.MCPServers, geminiManifest: gemini.MCPServers} {
		if s := servers["tix"]; len(servers) != 1 || s.Command != "tix" || !slices.Equal(s.Args, []string{"mcp"}) {
			t.Errorf("%s starts %+v, want the one server tix mcp", path, servers)
		}
	}
	if _, err := os.Stat(gemini.ContextFileName); gemini.ContextFileName == "" || err != nil {
		t.Errorf("the Gemini extension names context file %q: %v", gemini.ContextFileName, err)
	}
	var glama struct {
		Schema      string   `json:"$schema"`
		Maintainers []string `json:"maintainers"`
	}
	readJSON(t, glamaJSON, &glama)
	if len(glama.Maintainers) == 0 {
		t.Error("glama.json names no maintainer, so nobody can claim the listing")
	}
}
