package recipe

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var slugRe = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

func oneOf(value string, allowed ...string) bool {
	for _, a := range allowed {
		if value == a {
			return true
		}
	}
	return false
}

// Validate checks every cross-field rule. It returns all problems joined,
// not just the first one, so interactive and --yes modes can report
// everything wrong in one pass.
func (r Recipe) Validate() error {
	var problems []string
	add := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf(format, args...))
	}

	if !slugRe.MatchString(r.ProjectSlug) {
		add("project slug %q must match ^[a-z][a-z0-9-]*$", r.ProjectSlug)
	}
	if strings.TrimSpace(r.ProjectTitle) == "" {
		add("project title must not be empty")
	}
	if !oneOf(r.License, "mit", "apache-2.0", "none") {
		add("license %q must be one of: mit, apache-2.0, none", r.License)
	}
	if !oneOf(r.PythonVersion, "3.12", "3.13") {
		add("python version %q must be one of: 3.12, 3.13", r.PythonVersion)
	}
	if r.PackageManager != "uv" {
		add("package manager %q is not supported yet (only uv in v1; poetry is planned)", r.PackageManager)
	}

	if !oneOf(r.Database.Engine, "postgres", "sqlite", "none") {
		add("database engine %q must be one of: postgres, sqlite, none", r.Database.Engine)
	}
	if r.Database.Engine == "postgres" && !r.Database.Alembic {
		add("postgres requires alembic migrations (forced on)")
	}
	if r.Database.Engine == "none" && r.Database.Alembic {
		add("alembic requires a database engine")
	}

	if r.AdminUIs.PgAdmin && (!r.Postgres() || !r.Docker.Compose) {
		add("pgadmin requires database engine postgres and docker compose")
	}
	if r.AdminUIs.RedisAdmin && (!r.Cache.Redis || !r.Docker.Compose) {
		add("redis admin UI requires redis cache and docker compose")
	}

	if !oneOf(r.Auth.Mode, "none", "api-key", "jwt") {
		add("auth mode %q must be one of: none, api-key, jwt", r.Auth.Mode)
	}
	if r.Auth.Mode != "jwt" {
		a := r.Auth
		if a.OpenRegistration || a.RefreshTokens || a.DeviceTracking || a.RedisBlacklist ||
			a.EmailVerification || a.PasswordReset || a.SignupGateWebhook || a.RateLimiting {
			add("jwt sub-capabilities require auth mode jwt (mode is %q)", r.Auth.Mode)
		}
	}
	if r.JWT() {
		if !r.HasDB() {
			add("jwt auth requires a database engine (users are persisted)")
		}
		if r.Auth.DeviceTracking && !r.Auth.RefreshTokens {
			add("device tracking requires refresh tokens")
		}
		if r.Auth.RedisBlacklist && !r.Cache.Redis {
			add("redis token blacklist requires the redis cache")
		}
		if r.Auth.EmailVerification && !r.Email.Enabled {
			add("email verification requires the email feature")
		}
		if r.Auth.PasswordReset && !r.Email.Enabled {
			add("password reset requires the email feature")
		}
		if r.Auth.SignupGateWebhook && !r.Auth.OpenRegistration {
			add("signup gate webhook requires open registration")
		}
	}

	if r.Email.Enabled && r.Email.Provider != "smtp" {
		add("email provider %q must be smtp", r.Email.Provider)
	}

	if r.Frontend.Enabled {
		if !oneOf(r.Frontend.Flavor, "vite-react", "tanstack-start") {
			add("frontend flavor %q must be one of: vite-react, tanstack-start", r.Frontend.Flavor)
		}
		if !oneOf(r.Frontend.PackageManager, "bun", "pnpm", "npm") {
			add("frontend package manager %q must be one of: bun, pnpm, npm", r.Frontend.PackageManager)
		}
	}

	if !oneOf(r.CI.Provider, "github-actions", "none") {
		add("ci provider %q must be one of: github-actions, none", r.CI.Provider)
	}
	if r.CI.Provider == "none" && (r.CI.Test || r.CI.DockerBuildPush) {
		add("ci jobs require ci provider github-actions")
	}
	if r.CI.DockerBuildPush && !oneOf(r.CI.Registry, "ghcr", "dockerhub", "custom") {
		add("ci registry %q must be one of: ghcr, dockerhub, custom", r.CI.Registry)
	}

	if !oneOf(r.Secrets.Provider, "dotenv", "infisical") {
		add("secrets provider %q must be one of: dotenv, infisical", r.Secrets.Provider)
	}

	if r.Docs.Site && !r.Docs.Enabled {
		add("docs site requires docs to be enabled")
	}

	if r.Delivery != nil {
		if !oneOf(r.Delivery.Mode, "in-repo", "external-repo") {
			add("delivery mode %q must be one of: in-repo, external-repo", r.Delivery.Mode)
		}
		if !oneOf(r.Delivery.Registry, "ghcr", "dockerhub", "custom") {
			add("delivery registry %q must be one of: ghcr, dockerhub, custom", r.Delivery.Registry)
		}
		if !oneOf(r.Delivery.Secrets, "plain-k8s-secret", "infisical") {
			add("delivery secrets %q must be one of: plain-k8s-secret, infisical", r.Delivery.Secrets)
		}
	}

	if len(problems) > 0 {
		return errors.New("invalid recipe:\n  - " + strings.Join(problems, "\n  - "))
	}
	return nil
}

// TitleFromSlug derives a human title from a slug ("my-app" -> "My App").
func TitleFromSlug(slug string) string {
	words := make([]string, 0, strings.Count(slug, "-")+1)
	for _, p := range strings.Split(slug, "-") {
		if p == "" {
			continue
		}
		words = append(words, strings.ToUpper(p[:1])+p[1:])
	}
	return strings.Join(words, " ")
}
