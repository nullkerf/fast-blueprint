// Package wizard drives the interactive huh-based recipe builder.
// Every question is pre-filled from the recipe passed in (which already
// reflects CLI flags), so flags act as defaults rather than being re-asked
// from scratch.
package wizard

import (
	"fmt"

	"github.com/charmbracelet/huh"

	"fast-blueprint/internal/recipe"
	"fast-blueprint/internal/ui"
)

func slugValidator(s string) error {
	if s == "" {
		return fmt.Errorf("required")
	}
	for i, c := range s {
		if i == 0 {
			if c < 'a' || c > 'z' {
				return fmt.Errorf("must start with a lowercase letter")
			}
			continue
		}
		if c != '-' && (c < 'a' || c > 'z') && (c < '0' || c > '9') {
			return fmt.Errorf("lowercase letters, digits and dashes only")
		}
	}
	return nil
}

// Run walks the user through every page, mutating r in place.
// The caller validates the final recipe.
func Run(r *recipe.Recipe) error {
	if err := identityPage(r); err != nil {
		return err
	}
	if err := dataPage(r); err != nil {
		return err
	}
	if err := authPage(r); err != nil {
		return err
	}
	if err := frontendPage(r); err != nil {
		return err
	}
	if err := infraPage(r); err != nil {
		return err
	}
	return nil
}

func identityPage(r *recipe.Recipe) error {
	if r.ProjectTitle == "" {
		r.ProjectTitle = recipe.TitleFromSlug(r.ProjectSlug)
	}
	return huh.NewForm(huh.NewGroup(
		huh.NewInput().
			Title("Project slug").
			Description("Directory, package and container names (kebab-case).").
			Validate(slugValidator).
			Value(&r.ProjectSlug),
		huh.NewInput().
			Title("Project title").
			Description("Human-readable name used in docs and API metadata.").
			Value(&r.ProjectTitle),
		huh.NewSelect[string]().
			Title("License").
			Options(
				huh.NewOption("MIT", "mit"),
				huh.NewOption("Apache 2.0", "apache-2.0"),
				huh.NewOption("None (proprietary)", "none"),
			).
			Value(&r.License),
		huh.NewSelect[string]().
			Title("Python version").
			Options(huh.NewOption("3.13", "3.13"), huh.NewOption("3.12", "3.12")).
			Value(&r.PythonVersion),
	).Title("Identity")).Run()
}

func dataPage(r *recipe.Recipe) error {
	if err := huh.NewForm(huh.NewGroup(
		huh.NewSelect[string]().
			Title("Database").
			Options(
				huh.NewOption("PostgreSQL (async, alembic migrations)", "postgres"),
				huh.NewOption("SQLite (lightweight, file-based)", "sqlite"),
				huh.NewOption("None", "none"),
			).
			Value(&r.Database.Engine),
		huh.NewConfirm().
			Title("Redis cache?").
			Description("Async client, health-checked, used by auth extras.").
			Value(&r.Cache.Redis),
	).Title("Data")).Run(); err != nil {
		return err
	}

	switch r.Database.Engine {
	case "postgres":
		r.Database.Alembic = true
	case "sqlite":
		if err := huh.NewForm(huh.NewGroup(
			huh.NewConfirm().
				Title("Alembic migrations for SQLite?").
				Description("Off = tables created from code; on = full migration workflow.").
				Value(&r.Database.Alembic),
		)).Run(); err != nil {
			return err
		}
	default:
		r.Database.Alembic = false
	}
	return nil
}

func authPage(r *recipe.Recipe) error {
	if err := huh.NewForm(huh.NewGroup(
		huh.NewSelect[string]().
			Title("Authentication").
			Options(
				huh.NewOption("JWT (users, tokens, configurable extras)", "jwt"),
				huh.NewOption("API key (single shared X-API-Key secret)", "api-key"),
				huh.NewOption("None", "none"),
			).
			Value(&r.Auth.Mode),
	).Title("Auth")).Run(); err != nil {
		return err
	}

	if r.Auth.Mode != "jwt" {
		r.Auth = recipe.AuthConfig{Mode: r.Auth.Mode}
		r.Email = recipe.EmailConfig{Provider: "smtp"}
		return nil
	}
	if !r.HasDB() {
		fmt.Println(ui.Warning("JWT auth needs a database — enabling PostgreSQL."))
		r.Database = recipe.DatabaseConfig{Engine: "postgres", Alembic: true}
	}

	var caps []string
	preselect := func(on bool, v string) {
		if on {
			caps = append(caps, v)
		}
	}
	preselect(r.Auth.OpenRegistration, "registration")
	preselect(r.Auth.RefreshTokens, "refresh")
	preselect(r.Auth.DeviceTracking, "devices")
	preselect(r.Auth.RedisBlacklist, "blacklist")
	preselect(r.Auth.EmailVerification, "email-verification")
	preselect(r.Auth.PasswordReset, "password-reset")
	preselect(r.Auth.SignupGateWebhook, "signup-gate")
	preselect(r.Auth.RateLimiting, "rate-limit")

	options := []huh.Option[string]{
		huh.NewOption("Open registration (POST /auth/register)", "registration"),
		huh.NewOption("Rotating refresh tokens (httpOnly cookie)", "refresh"),
		huh.NewOption("Device tracking (refresh tokens bound to devices)", "devices"),
	}
	if r.Cache.Redis {
		options = append(options, huh.NewOption("Redis logout blacklist + user cache", "blacklist"))
	}
	options = append(options,
		huh.NewOption("Email verification on signup", "email-verification"),
		huh.NewOption("Password reset by email", "password-reset"),
		huh.NewOption("Signup gate webhook (external allow/deny, fail-closed)", "signup-gate"),
		huh.NewOption("Rate limiting on login/register", "rate-limit"),
	)

	if err := huh.NewForm(huh.NewGroup(
		huh.NewMultiSelect[string]().
			Title("JWT capabilities").
			Description("Space toggles, enter confirms.").
			Options(options...).
			Value(&caps),
	)).Run(); err != nil {
		return err
	}

	chosen := map[string]bool{}
	for _, c := range caps {
		chosen[c] = true
	}
	r.Auth.OpenRegistration = chosen["registration"]
	r.Auth.RefreshTokens = chosen["refresh"]
	r.Auth.DeviceTracking = chosen["devices"]
	r.Auth.RedisBlacklist = chosen["blacklist"]
	r.Auth.EmailVerification = chosen["email-verification"]
	r.Auth.PasswordReset = chosen["password-reset"]
	r.Auth.SignupGateWebhook = chosen["signup-gate"]
	r.Auth.RateLimiting = chosen["rate-limit"]

	// Normalize dependent choices instead of failing validation later.
	if r.Auth.DeviceTracking && !r.Auth.RefreshTokens {
		fmt.Println(ui.Warning("device tracking needs refresh tokens — enabling them."))
		r.Auth.RefreshTokens = true
	}
	if r.Auth.SignupGateWebhook && !r.Auth.OpenRegistration {
		fmt.Println(ui.Warning("signup gate needs open registration — enabling it."))
		r.Auth.OpenRegistration = true
	}
	// Email is driven entirely by the flows that need it — recompute rather
	// than latch, so deselecting both flows disables the email layer again.
	r.Email.Enabled = r.Auth.EmailVerification || r.Auth.PasswordReset
	r.Email.Provider = "smtp"
	return nil
}

func frontendPage(r *recipe.Recipe) error {
	if err := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().
			Title("Scaffold a frontend?").
			Description("Adds a client/ app wired to the API.").
			Value(&r.Frontend.Enabled),
	).Title("Frontend")).Run(); err != nil {
		return err
	}
	if !r.Frontend.Enabled {
		return nil
	}
	return huh.NewForm(huh.NewGroup(
		huh.NewSelect[string]().
			Title("Flavor").
			Options(
				huh.NewOption("Vite + React (SPA)", "vite-react"),
				huh.NewOption("TanStack Start (SSR)", "tanstack-start"),
			).
			Value(&r.Frontend.Flavor),
		huh.NewSelect[string]().
			Title("Package manager").
			Options(
				huh.NewOption("bun", "bun"),
				huh.NewOption("pnpm", "pnpm"),
				huh.NewOption("npm", "npm"),
			).
			Value(&r.Frontend.PackageManager),
		huh.NewConfirm().
			Title("Private npm registry auth?").
			Description("Threads a REGISTRY_TOKEN build secret through Dockerfiles and CI.").
			Value(&r.Frontend.PrivateRegistryAuth),
	)).Run()
}

func infraPage(r *recipe.Recipe) error {
	if err := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().
			Title("Docker Compose local stack?").
			Description("api + db/cache services, one-shot migrate profile.").
			Value(&r.Docker.Compose),
	).Title("Infrastructure")).Run(); err != nil {
		return err
	}

	if r.Docker.Compose {
		var fields []huh.Field
		if r.Postgres() {
			fields = append(fields, huh.NewConfirm().Title("pgAdmin UI?").Value(&r.AdminUIs.PgAdmin))
		}
		if r.Cache.Redis {
			fields = append(fields, huh.NewConfirm().Title("Redis admin UI?").Value(&r.AdminUIs.RedisAdmin))
		}
		if len(fields) > 0 {
			if err := huh.NewForm(huh.NewGroup(fields...)).Run(); err != nil {
				return err
			}
		}
	} else {
		r.AdminUIs = recipe.AdminUIConfig{}
	}

	useCI := r.CI.Provider == "github-actions"
	if err := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().
			Title("GitHub Actions CI?").
			Value(&useCI),
	)).Run(); err != nil {
		return err
	}
	if useCI {
		r.CI.Provider = "github-actions"
		if err := huh.NewForm(huh.NewGroup(
			huh.NewConfirm().Title("Test workflow (lint + typecheck + pytest)?").Value(&r.CI.Test),
			huh.NewConfirm().Title("Docker build & push workflow?").Value(&r.CI.DockerBuildPush),
		)).Run(); err != nil {
			return err
		}
		if r.CI.DockerBuildPush {
			if err := huh.NewForm(huh.NewGroup(
				huh.NewSelect[string]().
					Title("Container registry").
					Options(
						huh.NewOption("GitHub Container Registry (ghcr.io)", "ghcr"),
						huh.NewOption("Docker Hub", "dockerhub"),
						huh.NewOption("Custom", "custom"),
					).
					Value(&r.CI.Registry),
			)).Run(); err != nil {
				return err
			}
		}
	} else {
		r.CI = recipe.CIConfig{Provider: "none"}
	}

	if err := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().Title("Pre-commit hooks (ruff check + format)?").Value(&r.Precommit),
		huh.NewSelect[string]().
			Title("Secrets workflow").
			Options(
				huh.NewOption("dotenv (.env + committed .env.example)", "dotenv"),
				huh.NewOption("Infisical (documented export flow)", "infisical"),
			).
			Value(&r.Secrets.Provider),
		huh.NewConfirm().Title("Docs folder?").Value(&r.Docs.Enabled),
	)).Run(); err != nil {
		return err
	}
	if r.Docs.Enabled {
		return huh.NewForm(huh.NewGroup(
			huh.NewConfirm().
				Title("Full docs site (MkDocs Material)?").
				Description("No = a plain docs/README.md starter.").
				Value(&r.Docs.Site),
		)).Run()
	}
	r.Docs.Site = false
	return nil
}

// Confirm shows the final summary and asks for the go-ahead.
func Confirm(r recipe.Recipe) (bool, error) {
	fmt.Println()
	fmt.Println(ui.Summary(r))
	ok := true
	err := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().Title("Generate project?").Value(&ok),
	)).Run()
	return ok, err
}
