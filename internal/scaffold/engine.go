// Package scaffold renders embedded template layers into an in-memory file
// plan, detects conflicts against the target directory, and writes files
// only after the whole plan is computed (plan/write split).
//
// Template conventions (the whole engine contract):
//   - Every file under templates/ is a Go text/template with delimiters
//     [[ and ]] (chosen so Python dicts, YAML, Dockerfiles and GitHub
//     Actions' ${{ }} never collide with template syntax).
//   - The template data is recipe.Recipe.
//   - Path segments prefixed with "dot_" are rewritten to "." on output
//     (dot_github/workflows -> .github/workflows, dot_gitignore ->
//     .gitignore) so template files never act as live dotfiles inside
//     this repository.
//   - A file whose rendered content is empty/whitespace-only is dropped
//     from the plan (whole-file conditionals collapse the file away).
//     Files named ".gitkeep" are exempt.
//   - Later layers override earlier layers on path collision; an override
//     that renders empty removes the earlier file.
package scaffold

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"text/template"

	"fast-blueprint/internal/recipe"
)

// File is one planned output file.
type File struct {
	Path    string // relative to the target project root, "/"-separated
	Content []byte
}

// Plan is the result of rendering: what would be written, and what already
// exists at the destination.
type Plan struct {
	Files     []File
	Conflicts []string
}

// renameDot rewrites "dot_" path segment prefixes to ".".
func renameDot(rel string) string {
	segs := strings.Split(rel, "/")
	for i, s := range segs {
		if strings.HasPrefix(s, "dot_") {
			segs[i] = "." + strings.TrimPrefix(s, "dot_")
		}
	}
	return strings.Join(segs, "/")
}

// layersFor maps a recipe to the ordered template layers to overlay.
func layersFor(r recipe.Recipe) []string {
	layers := []string{"base"}
	switch r.Database.Engine {
	case "postgres":
		layers = append(layers, "features/db/postgres")
	case "sqlite":
		layers = append(layers, "features/db/sqlite")
	}
	if r.Database.Alembic {
		layers = append(layers, "features/db/alembic")
	}
	if r.Cache.Redis {
		layers = append(layers, "features/cache/redis")
	}
	switch r.Auth.Mode {
	case "api-key":
		layers = append(layers, "features/auth/apikey")
	case "jwt":
		layers = append(layers, "features/auth/jwt")
	}
	if r.Email.Enabled {
		layers = append(layers, "features/email/smtp")
	}
	if r.Frontend.Enabled {
		layers = append(layers, "features/frontend/"+r.Frontend.Flavor)
	}
	if r.Docker.Compose {
		layers = append(layers, "features/docker")
	}
	if r.GitHubCI() {
		layers = append(layers, "features/ci/github")
	}
	if r.Precommit {
		layers = append(layers, "features/precommit")
	}
	if r.Docs.Enabled {
		layers = append(layers, "features/docs")
	}
	return layers
}

// deliveryLayer maps a delivery config to its template layer.
func deliveryLayer(d recipe.DeliveryConfig) string {
	if d.Mode == "external-repo" {
		return "delivery/external"
	}
	return "delivery/in-repo"
}

// renderLayer renders every file of one layer into out (overriding existing
// entries; empty renders delete).
func renderLayer(out map[string][]byte, layer string, r recipe.Recipe) error {
	root := "templates/" + layer
	return fs.WalkDir(templatesFS, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == root {
				return fmt.Errorf("template layer %q missing from binary: %w", layer, err)
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		raw, err := templatesFS.ReadFile(p)
		if err != nil {
			return err
		}
		rel := renameDot(strings.TrimPrefix(p, root+"/"))

		tpl, err := template.New(rel).Delims("[[", "]]").Parse(string(raw))
		if err != nil {
			return fmt.Errorf("parse template %s/%s: %w", layer, rel, err)
		}
		var buf bytes.Buffer
		if err := tpl.Execute(&buf, r); err != nil {
			return fmt.Errorf("render template %s/%s: %w", layer, rel, err)
		}

		if len(bytes.TrimSpace(buf.Bytes())) == 0 && path.Base(rel) != ".gitkeep" {
			delete(out, rel) // conditional collapse: file vanishes
			return nil
		}
		content := buf.Bytes()
		// Normalize: strip leading blank lines left by top-of-file
		// conditionals, ensure trailing newline.
		content = bytes.TrimLeft(content, "\n")
		if !bytes.HasSuffix(content, []byte("\n")) {
			content = append(content, '\n')
		}
		out[rel] = content
		return nil
	})
}

// Render computes the full project file set for a recipe.
func Render(r recipe.Recipe) ([]File, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for _, layer := range layersFor(r) {
		if err := renderLayer(out, layer, r); err != nil {
			return nil, err
		}
	}
	return sortedFiles(out), nil
}

// RenderDelivery computes only the delivery layer file set for a recipe
// whose Delivery config is set.
func RenderDelivery(r recipe.Recipe) ([]File, error) {
	if r.Delivery == nil {
		return nil, fmt.Errorf("recipe has no delivery configuration")
	}
	if err := r.Validate(); err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	if err := renderLayer(out, deliveryLayer(*r.Delivery), r); err != nil {
		return nil, err
	}
	return sortedFiles(out), nil
}

func sortedFiles(m map[string][]byte) []File {
	files := make([]File, 0, len(m))
	for p, c := range m {
		files = append(files, File{Path: p, Content: c})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files
}

// ComputePlan diffs planned files against the target directory.
func ComputePlan(files []File, target string) Plan {
	plan := Plan{Files: files}
	for _, f := range files {
		if _, err := os.Stat(filepath.Join(target, filepath.FromSlash(f.Path))); err == nil {
			plan.Conflicts = append(plan.Conflicts, f.Path)
		}
	}
	return plan
}

// Write materializes the plan under target. It is the only function in this
// package that mutates the filesystem.
func Write(files []File, target string) error {
	for _, f := range files {
		dest := filepath.Join(target, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, f.Content, 0o644); err != nil {
			return err
		}
	}
	return nil
}
