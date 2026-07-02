package scaffold

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"fast-blueprint/internal/recipe"
)

// --- Recipe matrix -------------------------------------------------------

func minimalRecipe() recipe.Recipe {
	r := recipe.Default()
	r.ProjectSlug = "bare-api"
	r.ProjectTitle = "Bare API"
	r.Database = recipe.DatabaseConfig{Engine: "none"}
	r.Auth = recipe.AuthConfig{Mode: "none"}
	r.Docker.Compose = false
	r.CI = recipe.CIConfig{Provider: "none"}
	r.Precommit = false
	r.Docs = recipe.DocsConfig{}
	r.License = "none"
	return r
}

func microserviceRecipe() recipe.Recipe {
	r := recipe.Default()
	r.ProjectSlug = "widget-service"
	r.ProjectTitle = "Widget Service"
	r.Auth = recipe.AuthConfig{Mode: "api-key"}
	r.CI = recipe.CIConfig{Provider: "github-actions", Test: true, DockerBuildPush: true, Registry: "ghcr"}
	return r
}

func fullRecipe() recipe.Recipe {
	r := recipe.Default()
	r.ProjectSlug = "kitchen-sink"
	r.ProjectTitle = "Kitchen Sink"
	r.License = "apache-2.0"
	r.Cache.Redis = true
	r.AdminUIs = recipe.AdminUIConfig{PgAdmin: true, RedisAdmin: true}
	r.Auth = recipe.AuthConfig{
		Mode:              "jwt",
		OpenRegistration:  true,
		RefreshTokens:     true,
		DeviceTracking:    true,
		RedisBlacklist:    true,
		EmailVerification: true,
		PasswordReset:     true,
		SignupGateWebhook: true,
		RateLimiting:      true,
	}
	r.Email = recipe.EmailConfig{Enabled: true, Provider: "smtp"}
	r.Frontend = recipe.FrontendConfig{Enabled: true, Flavor: "vite-react", PackageManager: "bun", PrivateRegistryAuth: true}
	r.CI = recipe.CIConfig{Provider: "github-actions", Test: true, DockerBuildPush: true, Registry: "ghcr"}
	r.Docs = recipe.DocsConfig{Enabled: true, Site: true}
	return r
}

func sqliteJwtRecipe() recipe.Recipe {
	r := recipe.Default()
	r.ProjectSlug = "notes-api"
	r.ProjectTitle = "Notes API"
	r.Database = recipe.DatabaseConfig{Engine: "sqlite", Alembic: false}
	r.Auth = recipe.AuthConfig{Mode: "jwt", OpenRegistration: true, RefreshTokens: false}
	r.Docker.Compose = false
	r.CI = recipe.CIConfig{Provider: "github-actions", Test: true}
	return r
}

func tanstackRecipe() recipe.Recipe {
	r := microserviceRecipe()
	r.ProjectSlug = "dash-api"
	r.ProjectTitle = "Dash API"
	r.Frontend = recipe.FrontendConfig{Enabled: true, Flavor: "tanstack-start", PackageManager: "pnpm"}
	return r
}

// jwtRefreshNoDevicesRecipe exercises refresh tokens ON with device-tracking
// OFF plus rate-limiting and the signup gate — a combination whose auth-service
// line lengths differ from the full recipe (devices ON), and which caught a
// real formatting bug the original 5-recipe matrix missed.
func jwtRefreshNoDevicesRecipe() recipe.Recipe {
	r := recipe.Default()
	r.ProjectSlug = "gated-api"
	r.ProjectTitle = "Gated API"
	r.Auth = recipe.AuthConfig{
		Mode: "jwt", OpenRegistration: true, RefreshTokens: true,
		SignupGateWebhook: true, RateLimiting: true,
	}
	return r
}

// redisAuthRecipe exercises the redis-backed auth paths (logout blacklist +
// redis-backed rate limiting) without device tracking or email flows.
func redisAuthRecipe() recipe.Recipe {
	r := recipe.Default()
	r.ProjectSlug = "session-api"
	r.ProjectTitle = "Session API"
	r.Cache.Redis = true
	r.Auth = recipe.AuthConfig{
		Mode: "jwt", OpenRegistration: true, RefreshTokens: true,
		RedisBlacklist: true, RateLimiting: true,
	}
	return r
}

var matrix = map[string]func() recipe.Recipe{
	"minimal":        minimalRecipe,
	"microservice":   microserviceRecipe,
	"full":           fullRecipe,
	"sqlite-jwt":     sqliteJwtRecipe,
	"tanstack":       tanstackRecipe,
	"jwt-no-devices": jwtRefreshNoDevicesRecipe,
	"redis-auth":     redisAuthRecipe,
}

// --- Helpers -------------------------------------------------------------

func fileMap(files []File) map[string][]byte {
	m := make(map[string][]byte, len(files))
	for _, f := range files {
		m[f.Path] = f.Content
	}
	return m
}

func assertHas(t *testing.T, m map[string][]byte, paths ...string) {
	t.Helper()
	for _, p := range paths {
		if _, ok := m[p]; !ok {
			t.Errorf("expected file %s missing from plan", p)
		}
	}
}

func assertNotHas(t *testing.T, m map[string][]byte, paths ...string) {
	t.Helper()
	for _, p := range paths {
		if _, ok := m[p]; ok {
			t.Errorf("file %s should NOT be in plan", p)
		}
	}
}

var actionRe = regexp.MustCompile(`\[\[-? *(\.|if |end|else|range )`)

func checkNoLeakedMarkers(t *testing.T, m map[string][]byte) {
	t.Helper()
	for p, c := range m {
		if actionRe.Match(c) {
			t.Errorf("%s contains unrendered template markers", p)
		}
	}
}

func checkForbiddenStrings(t *testing.T, m map[string][]byte) {
	t.Helper()
	forbidden := []string{"eduqlasse", "eduteq", "EduTech", "calculus", "teacher-craft"}
	for p, c := range m {
		lower := strings.ToLower(string(c))
		for _, f := range forbidden {
			if strings.Contains(lower, strings.ToLower(f)) {
				t.Errorf("%s contains forbidden org-specific string %q", p, f)
			}
		}
	}
}

// pythonCompile writes all .py files to a temp dir and runs py_compile.
func pythonCompile(t *testing.T, m map[string][]byte) {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not available")
	}
	dir := t.TempDir()
	var pyFiles []string
	for p, c := range m {
		if !strings.HasSuffix(p, ".py") {
			continue
		}
		dest := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dest, c, 0o644); err != nil {
			t.Fatal(err)
		}
		pyFiles = append(pyFiles, dest)
	}
	if len(pyFiles) == 0 {
		return
	}
	args := append([]string{"-m", "py_compile"}, pyFiles...)
	out, err := exec.Command(python, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("py_compile failed:\n%s", out)
	}
}

func checkYAML(t *testing.T, m map[string][]byte) {
	t.Helper()
	for p, c := range m {
		if strings.HasSuffix(p, ".yml") || strings.HasSuffix(p, ".yaml") {
			var v any
			if err := yaml.Unmarshal(c, &v); err != nil {
				t.Errorf("%s is not valid YAML: %v", p, err)
			}
		}
		if strings.HasSuffix(p, ".json") {
			var v any
			if err := json.Unmarshal(c, &v); err != nil {
				t.Errorf("%s is not valid JSON: %v", p, err)
			}
		}
	}
}

// --- Tests ---------------------------------------------------------------

func TestRenderMatrix(t *testing.T) {
	for name, build := range matrix {
		t.Run(name, func(t *testing.T) {
			files, err := Render(build())
			if err != nil {
				t.Fatalf("render failed: %v", err)
			}
			m := fileMap(files)
			assertHas(t, m,
				"server/__init__.py", "server/__main__.py", "server/config.py",
				"server/routes/health.py", "pyproject.toml", "justfile",
				".env.example", ".gitignore", "README.md", "tests/conftest.py",
				"tests/test_health.py",
			)
			checkNoLeakedMarkers(t, m)
			checkForbiddenStrings(t, m)
			checkYAML(t, m)
			pythonCompile(t, m)
		})
	}
}

func TestMinimalRecipeExclusions(t *testing.T) {
	files, err := Render(minimalRecipe())
	if err != nil {
		t.Fatal(err)
	}
	m := fileMap(files)
	assertNotHas(t, m,
		"server/db/__init__.py", "server/cache.py", "alembic.ini",
		"docker-compose.yml", "Dockerfile", ".pre-commit-config.yaml",
		"LICENSE", "server/routes/auth.py", "server/exceptions/auth.py",
		".github/workflows/test.yml", "docs/README.md", "mkdocs.yml",
	)
	// No auth/db/redis => config must not reference their settings.
	cfg := string(m["server/config.py"])
	for _, banned := range []string{"DATABASE_URL", "REDIS_URL", "AUTH_SECRET", "API_KEY", "MAIL_"} {
		if strings.Contains(cfg, banned) {
			t.Errorf("minimal config.py should not contain %s", banned)
		}
	}
}

func TestMicroserviceRecipeContents(t *testing.T) {
	files, err := Render(microserviceRecipe())
	if err != nil {
		t.Fatal(err)
	}
	m := fileMap(files)
	assertHas(t, m,
		"server/db/__init__.py", "alembic.ini", "migrations/env.py",
		"server/services/dependencies.py", "server/exceptions/auth.py",
		"docker-compose.yml", "Dockerfile",
		".github/workflows/test.yml", ".github/workflows/docker-build.yml",
		"LICENSE",
	)
	assertNotHas(t, m, "server/routes/auth.py", "server/cache.py")
	if !strings.Contains(string(m["server/services/dependencies.py"]), "X-API-Key") {
		t.Error("api-key dependency missing header check")
	}
	if !strings.Contains(string(m["LICENSE"]), "MIT License") {
		t.Error("expected MIT license text")
	}
}

func TestFullRecipeContents(t *testing.T) {
	files, err := Render(fullRecipe())
	if err != nil {
		t.Fatal(err)
	}
	m := fileMap(files)
	assertHas(t, m,
		"server/cache.py", "server/routes/auth.py", "server/db/auth/schema.py",
		"server/services/auth/service.py", "server/services/auth/dependencies.py",
		"server/services/auth/signup_gate.py", "server/services/auth/rate_limit.py",
		"server/services/email/service.py", "tests/test_auth.py",
		"client/package.json", "client/Dockerfile", "mkdocs.yml", "docs/index.md",
	)
	assertNotHas(t, m, "docs/README.md")
	if !strings.Contains(string(m["LICENSE"]), "Apache License") {
		t.Error("expected Apache license text")
	}
	compose := string(m["docker-compose.yml"])
	for _, svc := range []string{"api:", "db:", "cache:", "pgadmin:", "redis-admin:", "migrate:", "client:"} {
		if !strings.Contains(compose, svc) {
			t.Errorf("compose missing service %s", svc)
		}
	}
	// The one-shot migrate service must see live models for autogenerate.
	if strings.Count(compose, "./server:/code/server") != 2 {
		t.Error("compose migrate service should bind-mount ./server like api does")
	}
	authRoutes := string(m["server/routes/auth.py"])
	if !strings.Contains(authRoutes, `@router.get("/devices")`) {
		t.Error("device tracking should expose GET /auth/devices")
	}
	// Rate limiting covers both login and register (the §9 gap-fix).
	if strings.Count(authRoutes, "@limiter.limit(") != 2 {
		t.Error("expected limiter decorators on login AND register")
	}
}

func TestSqliteJwtNoAlembicNoCompose(t *testing.T) {
	files, err := Render(sqliteJwtRecipe())
	if err != nil {
		t.Fatal(err)
	}
	m := fileMap(files)
	assertNotHas(t, m, "alembic.ini", "migrations/env.py", "docker-compose.yml", "Dockerfile")
	assertHas(t, m, "server/db/__init__.py", "server/routes/auth.py")
	// RefreshTokens off: no refresh route, no cookie handling.
	authRoutes := string(m["server/routes/auth.py"])
	if strings.Contains(authRoutes, "refresh") || strings.Contains(authRoutes, "Refresh") {
		t.Error("refresh flow should be absent when RefreshTokens=false")
	}
	// Justfile must use plain uv alembic... actually alembic off entirely:
	if strings.Contains(string(m["justfile"]), "migrate") {
		t.Error("justfile should have no migrate recipe without alembic")
	}
}

func TestDeliveryRender(t *testing.T) {
	for _, mode := range []string{"in-repo", "external-repo"} {
		for _, secrets := range []string{"plain-k8s-secret", "infisical"} {
			t.Run(mode+"/"+secrets, func(t *testing.T) {
				r := microserviceRecipe()
				r.Delivery = &recipe.DeliveryConfig{
					Mode: mode, Registry: "ghcr", Ingress: true, SSO: true, Secrets: secrets,
				}
				files, err := RenderDelivery(r)
				if err != nil {
					t.Fatalf("delivery render failed: %v", err)
				}
				if len(files) == 0 {
					t.Fatal("delivery render produced no files")
				}
				m := fileMap(files)
				checkYAML(t, m)
				checkForbiddenStrings(t, m)
			})
		}
	}
}

func TestConflictDetection(t *testing.T) {
	files := []File{{Path: "a/b.txt", Content: []byte("x")}}
	dir := t.TempDir()
	plan := ComputePlan(files, dir)
	if len(plan.Conflicts) != 0 {
		t.Fatal("no conflicts expected in empty dir")
	}
	if err := Write(files, dir); err != nil {
		t.Fatal(err)
	}
	plan = ComputePlan(files, dir)
	if len(plan.Conflicts) != 1 {
		t.Fatal("expected 1 conflict after write")
	}
}

func TestMaterializeEnv(t *testing.T) {
	example := []byte("FASTAPI_ENV=development\nPOSTGRES_PASSWORD=changeme\nDATABASE_URL=postgresql+asyncpg://dev:changeme@localhost:5432/x\nAUTH_SECRET=changeme\n")
	out := string(MaterializeEnv(example))
	if strings.Contains(out, "POSTGRES_PASSWORD=changeme") || strings.Contains(out, "AUTH_SECRET=changeme") {
		t.Fatal("secrets not replaced")
	}
	if strings.Contains(out, ":changeme@") {
		t.Fatal("URL-embedded password not rewritten")
	}
	// URL password must equal the generated POSTGRES_PASSWORD.
	var pg, url string
	for _, line := range strings.Split(out, "\n") {
		if v, ok := strings.CutPrefix(line, "POSTGRES_PASSWORD="); ok {
			pg = v
		}
		if v, ok := strings.CutPrefix(line, "DATABASE_URL="); ok {
			url = v
		}
	}
	if pg == "" || !strings.Contains(url, ":"+pg+"@") {
		t.Fatalf("URL password mismatch: %s / %s", pg, url)
	}
}

// renderToDir renders a recipe's full file set into a fresh temp dir, exactly
// as `new` would write it, so external tools (ruff, uv, mypy, pytest) see the
// real generated project including pyproject.toml config.
func renderToDir(t *testing.T, r recipe.Recipe) string {
	t.Helper()
	files, err := Render(r)
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	dir := t.TempDir()
	if err := Write(files, dir); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	return dir
}

// TestGeneratedProjectsLint runs the exact ruff gates the generated CI and
// justfile run (`ruff check .`, `ruff format --check .`) against every recipe
// in the matrix. It catches import-ordering, dead-noqa and formatting defects
// that py_compile cannot — the class of bug that would turn a freshly
// generated project's first CI run red. Skipped when ruff is not installed.
func TestGeneratedProjectsLint(t *testing.T) {
	if _, err := exec.LookPath("ruff"); err != nil {
		t.Skip("ruff not available")
	}
	for name, build := range matrix {
		t.Run(name, func(t *testing.T) {
			dir := renderToDir(t, build())
			for _, args := range [][]string{{"check", "."}, {"format", "--check", "."}} {
				cmd := exec.Command("ruff", args...)
				cmd.Dir = dir
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Errorf("ruff %v failed:\n%s", args, out)
				}
			}
		})
	}
}

// TestGeneratedProjectsSmoke is the full §12 integration smoke test: for every
// recipe it installs dependencies and runs the generated project's own quality
// gates (ruff, mypy, pytest), proving the code imports, type-checks and passes
// its tests. It is slow and needs network + uv, so it only runs when FBP_SMOKE
// is set (intended for CI).
func TestGeneratedProjectsSmoke(t *testing.T) {
	if os.Getenv("FBP_SMOKE") == "" {
		t.Skip("set FBP_SMOKE=1 to run the full uv/mypy/pytest smoke test")
	}
	if _, err := exec.LookPath("uv"); err != nil {
		t.Skip("uv not available")
	}
	for name, build := range matrix {
		t.Run(name, func(t *testing.T) {
			dir := renderToDir(t, build())
			run := func(bin string, args ...string) {
				cmd := exec.Command(bin, args...)
				cmd.Dir = dir
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%s %v failed:\n%s", bin, args, out)
				}
			}
			run("uv", "sync")
			run("uv", "run", "ruff", "check", ".")
			run("uv", "run", "ruff", "format", "--check", ".")
			run("uv", "run", "mypy", "server")
			run("uv", "run", "pytest", "-q", "tests")
		})
	}
}
