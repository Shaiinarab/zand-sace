package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixtureRoot builds a throwaway repository root that satisfies every input the
// exporter needs, so these tests never depend on the real content folders or on
// `npm run build:assets` having run first.
func fixtureRoot(t *testing.T, withJS bool) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"web/static/site.css":                   "body{}",
		"vendor/htmx/htmx.min.js":               "// vendored htmx (test fixture)\n",
		"vendor/fonts/vazirmatn-variable.woff2": "wOF2-fixture",
		"vendor/fonts/space-mono-400.ttf":       "ttf-fixture",
		"vendor/fonts/space-mono-700.ttf":       "ttf-fixture",
		"00-governance/90-day-roadmap.md":       "# Roadmap\n\nphase one\n",
		"07-roadmap/README.md":                  "# چهار سال\n\n## سال ۱\n",
		"07-roadmap/sideways.md":                "# مسیرهای فرعی\n\n| اصلی | فرعی |\n|---|---|\n",
		"public/sace-emblem.webp":               "webp-fixture",
		"public/sace-logo.webp":                 "webp-fixture",
	}
	if withJS {
		files["web/static/js/app.js"] = "console.log(1)\n"
	}
	for dir, group := range groupsToSlug() {
		files[filepath.Join(dir, "sample.md")] = "# " + group + " doc\n\nbody\n"
	}
	for name, body := range files {
		target := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", target, err)
		}
		if err := os.WriteFile(target, []byte(body), 0o644); err != nil {
			t.Fatalf("write %s: %v", target, err)
		}
	}
	return root
}

// groupsToSlug maps each content group to a stable label used only for fixture text.
func groupsToSlug() map[string]string {
	out := make(map[string]string, len(groups))
	for _, g := range groups {
		out[g] = g
	}
	return out
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("expected %s to exist: %v", path, err)
	}
	return string(data)
}

// TestExportProducesEveryRoute is the check the CI file used to repeat by hand.
// It walks the same `Paths` table the exporter walks, so a route can never be
// added to the site without a page, and a page can never silently disappear.
func TestExportProducesEveryRoute(t *testing.T) {
	root := fixtureRoot(t, true)
	out := filepath.Join(t.TempDir(), "dist")
	if err := Export(root, out, "/base", "https://example.test"); err != nil {
		t.Fatalf("Export: %v", err)
	}

	required := []string{
		"index.html",
		"programs/index.html",
		"docs/index.html",
		"roadmap/index.html",
		"terminal/index.html",
		"404.html",
		"sitemap.xml",
		"robots.txt",
		"assets/site.css",
		"assets/app.js",
		"sace-logo.webp",
		"assets/sace-emblem.webp",
		"assets/htmx.min.js",
		"assets/fonts/vazirmatn-variable.woff2",
		"assets/fonts/space-mono-400.ttf",
		"workshops/index.html",
	}
	for _, rel := range required {
		if info, err := os.Stat(filepath.Join(out, filepath.FromSlash(rel))); err != nil || info.Size() == 0 {
			t.Errorf("missing or empty %s", rel)
		}
	}
	// .nojekyll must exist but is deliberately empty, so check presence only.
	if _, err := os.Stat(filepath.Join(out, ".nojekyll")); err != nil {
		t.Errorf("missing .nojekyll: %v", err)
	}

	for _, p := range Paths {
		if _, err := os.Stat(filepath.Join(out, "programs", p.Slug, "index.html")); err != nil {
			t.Errorf("missing program page for %q: %v", p.Slug, err)
		}
		if !p.External {
			if _, err := os.Stat(filepath.Join(out, "docs", "workshops", p.Slug, "index.html")); err != nil {
				t.Errorf("missing legacy doc route for %q: %v", p.Slug, err)
			}
		}
	}

	for _, group := range groups {
		if _, err := os.Stat(filepath.Join(out, "docs", group, "sample", "index.html")); err != nil {
			t.Errorf("missing doc page for group %q: %v", group, err)
		}
	}
}

// TestExportAppliesBasePath guards the GitHub Pages sub-path deployment, where
// every asset URL must be prefixed or the site loads unstyled.
func TestExportAppliesBasePath(t *testing.T) {
	root := fixtureRoot(t, true)
	out := filepath.Join(t.TempDir(), "dist")
	if err := Export(root, out, "/sace-hub", "https://example.test"); err != nil {
		t.Fatalf("Export: %v", err)
	}
	home := mustRead(t, filepath.Join(out, "index.html"))
	if !strings.Contains(home, `/sace-hub/assets/site.css`) {
		t.Error("stylesheet URL is missing the base path")
	}
	if !strings.Contains(home, `/sace-hub/programs/`) {
		t.Error("navigation URLs are missing the base path")
	}
}

// TestExportEmitsNoSprintfGarbage pins the shell template's verb/argument count.
// A mismatch appends "%!(EXTRA string=...)" to the end of every single page.
func TestExportEmitsNoSprintfGarbage(t *testing.T) {
	root := fixtureRoot(t, true)
	out := filepath.Join(t.TempDir(), "dist")
	if err := Export(root, out, "", "https://example.test"); err != nil {
		t.Fatalf("Export: %v", err)
	}
	err := filepath.WalkDir(out, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}
		if entry.Name() != "index.html" && entry.Name() != "404.html" {
			return nil
		}
		body, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if strings.Contains(string(body), "%!(EXTRA") {
			return &sprintfGarbageError{path: path}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("formatting garbage in generated output: %v", err)
	}
}

type sprintfGarbageError struct{ path string }

func (e *sprintfGarbageError) Error() string { return e.path + " contains %!(EXTRA" }

// TestSearchBoxIsWiredOncePerPage pins the search wiring on both listing pages:
// one input, one results region, and an endpoint that htmx can actually reach.
// The template once emitted "/api/search/api/search" because the base path was
// concatenated onto a value that already contained the route.
func TestSearchBoxIsWiredOncePerPage(t *testing.T) {
	root := fixtureRoot(t, true)
	out := filepath.Join(t.TempDir(), "dist")
	if err := Export(root, out, "/sace-hub", "https://example.test"); err != nil {
		t.Fatalf("Export: %v", err)
	}

	const endpoint = `/sace-hub/api/search`
	for _, rel := range []string{"index.html", "programs/index.html"} {
		body := mustRead(t, filepath.Join(out, filepath.FromSlash(rel)))
		for _, hook := range []string{`id="path-search"`, `id="path-results"`, `data-path-card`} {
			if !strings.Contains(body, hook) {
				t.Errorf("%s is missing %s", rel, hook)
			}
		}
		if n := strings.Count(body, `id="path-search"`); n != 1 {
			t.Errorf("%s has %d search inputs, want exactly 1", rel, n)
		}
		if n := strings.Count(body, `id="path-results"`); n != 1 {
			t.Errorf("%s has %d results regions, want exactly 1", rel, n)
		}
		if !strings.Contains(body, `hx-get="`+endpoint+`"`) {
			t.Errorf("%s does not point htmx at %s", rel, endpoint)
		}
		if strings.Contains(body, "/api/search/api/search") {
			t.Errorf("%s builds the search URL twice", rel)
		}
	}
}

// TestExportNeverDoublePrefixesNavLinks pins the template/argument contract for
// every "%s/programs/" and "%s/docs/" template: the caller must pass the bare base,
// not href(base, "/programs"), or the emitted link repeats the segment
// (/base/programs/programs/) and 404s in production while looking fine in tests
// that only assert the base path appears somewhere.
func TestExportNeverDoublePrefixesNavLinks(t *testing.T) {
	root := fixtureRoot(t, true)
	out := filepath.Join(t.TempDir(), "dist")
	if err := Export(root, out, "/sace-hub", "https://example.test"); err != nil {
		t.Fatalf("Export: %v", err)
	}
	forbidden := []string{"/programs/programs/", "/docs/docs/"}
	err := filepath.WalkDir(out, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || !strings.HasSuffix(entry.Name(), ".html") {
			return walkErr
		}
		body, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		for _, f := range forbidden {
			if strings.Contains(string(body), f) {
				return &sprintfGarbageError{path: path + " contains double-prefixed " + f}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// Positive control: the corrected links must actually be present, so this test
	// cannot pass merely because the links vanished.
	home := mustRead(t, filepath.Join(out, "index.html"))
	for _, want := range []string{`/sace-hub/programs/`, `/sace-hub/docs/`} {
		if !strings.Contains(home, want) {
			t.Errorf("home is missing nav link %s", want)
		}
	}
}

// TestExportFailsBeforeDestroyingOutput pins the ordering fix: a missing input
// must not leave a half-built site behind for Pages to publish.
func TestExportFailsBeforeDestroyingOutput(t *testing.T) {
	root := fixtureRoot(t, false) // app.js intentionally absent
	out := filepath.Join(t.TempDir(), "dist")
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatalf("seed output dir: %v", err)
	}
	sentinel := filepath.Join(out, "previous.html")
	if err := os.WriteFile(sentinel, []byte("last good deploy"), 0o644); err != nil {
		t.Fatalf("seed sentinel: %v", err)
	}

	err := Export(root, out, "", "https://example.test")
	if err == nil {
		t.Fatal("expected an error when a compiled asset is missing")
	}
	if !strings.Contains(err.Error(), "npm run build:assets") {
		t.Errorf("error should point at the missing build step, got: %v", err)
	}
	if _, statErr := os.Stat(sentinel); statErr != nil {
		t.Errorf("previous output was destroyed before validation: %v", statErr)
	}
}
