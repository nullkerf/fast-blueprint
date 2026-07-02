package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"

	"fast-blueprint/internal/recipe"
	"fast-blueprint/internal/scaffold"
	"fast-blueprint/internal/ui"
	"fast-blueprint/internal/wizard"
)

type newFlags struct {
	yes       bool
	force     bool
	out       string
	noGit     bool
	noInstall bool

	title   string
	license string
	python  string

	db      string
	alembic bool
	redis   bool
	pgadmin bool
	rdadmin bool

	auth         string
	registration bool
	refresh      bool
	devices      bool
	blacklist    bool
	emailVerify  bool
	pwReset      bool
	signupGate   bool
	rateLimit    bool

	frontend   bool
	flavor     string
	frontendPM string
	privateReg bool

	noCompose bool
	ci        string
	ciTest    bool
	ciDocker  bool
	registry  string

	noPrecommit bool
	secrets     string
	noDocs      bool
	docsSite    bool
}

var nf newFlags

var newCmd = &cobra.Command{
	Use:   "new [slug]",
	Short: "Scaffold a new project",
	Args:  cobra.MaximumNArgs(1),
	RunE:  runNew,
}

func init() {
	f := newCmd.Flags()
	f.BoolVarP(&nf.yes, "yes", "y", false, "non-interactive: build entirely from flags + defaults")
	f.BoolVar(&nf.force, "force", false, "overwrite conflicting files")
	f.StringVarP(&nf.out, "out", "o", ".", "parent directory for the new project")
	f.BoolVar(&nf.noGit, "no-git", false, "skip git init")
	f.BoolVar(&nf.noInstall, "no-install", false, "skip uv sync / hook installation")

	f.StringVar(&nf.title, "title", "", "project title (default: derived from slug)")
	f.StringVar(&nf.license, "license", "mit", "license: mit|apache-2.0|none")
	f.StringVar(&nf.python, "python", "3.13", "python version: 3.12|3.13")

	f.StringVar(&nf.db, "db", "postgres", "database engine: postgres|sqlite|none")
	f.BoolVar(&nf.alembic, "alembic", true, "alembic migrations (forced on for postgres)")
	f.BoolVar(&nf.redis, "redis", false, "redis cache")
	f.BoolVar(&nf.pgadmin, "pgadmin", false, "pgAdmin compose service")
	f.BoolVar(&nf.rdadmin, "redis-admin", false, "redis admin UI compose service")

	f.StringVar(&nf.auth, "auth", "jwt", "auth mode: none|api-key|jwt")
	f.BoolVar(&nf.registration, "registration", true, "jwt: open registration endpoint")
	f.BoolVar(&nf.refresh, "refresh", true, "jwt: rotating refresh tokens")
	f.BoolVar(&nf.devices, "devices", false, "jwt: device tracking")
	f.BoolVar(&nf.blacklist, "blacklist", false, "jwt: redis logout blacklist (needs --redis)")
	f.BoolVar(&nf.emailVerify, "email-verification", false, "jwt: email verification flow")
	f.BoolVar(&nf.pwReset, "password-reset", false, "jwt: password reset flow")
	f.BoolVar(&nf.signupGate, "signup-gate", false, "jwt: external signup gate webhook")
	f.BoolVar(&nf.rateLimit, "rate-limit", false, "jwt: rate limiting on auth endpoints")

	f.BoolVar(&nf.frontend, "frontend", false, "scaffold a client/ frontend")
	f.StringVar(&nf.flavor, "frontend-flavor", "vite-react", "frontend flavor: vite-react|tanstack-start")
	f.StringVar(&nf.frontendPM, "frontend-pm", "bun", "frontend package manager: bun|pnpm|npm")
	f.BoolVar(&nf.privateReg, "private-registry", false, "private npm registry auth wiring")

	f.BoolVar(&nf.noCompose, "no-compose", false, "skip docker compose")
	f.StringVar(&nf.ci, "ci", "github-actions", "ci provider: github-actions|none")
	f.BoolVar(&nf.ciTest, "ci-test", true, "ci test workflow")
	f.BoolVar(&nf.ciDocker, "ci-docker", false, "ci docker build+push workflow")
	f.StringVar(&nf.registry, "registry", "ghcr", "container registry: ghcr|dockerhub|custom")

	f.BoolVar(&nf.noPrecommit, "no-precommit", false, "skip pre-commit config")
	f.StringVar(&nf.secrets, "secrets", "dotenv", "secrets workflow: dotenv|infisical")
	f.BoolVar(&nf.noDocs, "no-docs", false, "skip docs folder")
	f.BoolVar(&nf.docsSite, "docs-site", false, "full MkDocs Material site instead of plain docs/")

	rootCmd.AddCommand(newCmd)
}

func recipeFromFlags(cmd *cobra.Command, slug string) recipe.Recipe {
	changed := cmd.Flags().Changed
	r := recipe.Default()
	r.ProjectSlug = slug
	r.ProjectTitle = nf.title
	if r.ProjectTitle == "" && slug != "" {
		r.ProjectTitle = recipe.TitleFromSlug(slug)
	}
	r.License = nf.license
	r.PythonVersion = nf.python

	r.Database.Engine = nf.db
	// Alembic follows the engine default, but an explicit --alembic on a
	// database-less recipe must fail validation, not silently vanish.
	r.Database.Alembic = nf.alembic && (nf.db != "none" || changed("alembic"))
	if nf.db == "postgres" {
		r.Database.Alembic = true
	}
	r.Cache.Redis = nf.redis
	r.AdminUIs.PgAdmin = nf.pgadmin
	r.AdminUIs.RedisAdmin = nf.rdadmin

	r.Auth = recipe.AuthConfig{Mode: nf.auth}
	// jwt sub-capability flags: with --auth jwt they all apply (some default
	// on); with another mode only explicitly-passed ones are kept, so
	// validation names the contradiction instead of ignoring the flag.
	jwt := nf.auth == "jwt"
	keep := func(name string, value bool) bool { return value && (jwt || changed(name)) }
	r.Auth.OpenRegistration = keep("registration", nf.registration)
	r.Auth.RefreshTokens = keep("refresh", nf.refresh)
	r.Auth.DeviceTracking = keep("devices", nf.devices)
	r.Auth.RedisBlacklist = keep("blacklist", nf.blacklist)
	r.Auth.EmailVerification = keep("email-verification", nf.emailVerify)
	r.Auth.PasswordReset = keep("password-reset", nf.pwReset)
	r.Auth.SignupGateWebhook = keep("signup-gate", nf.signupGate)
	r.Auth.RateLimiting = keep("rate-limit", nf.rateLimit)
	r.Email.Enabled = r.Auth.EmailVerification || r.Auth.PasswordReset
	r.Email.Provider = "smtp"

	r.Frontend.Enabled = nf.frontend
	r.Frontend.Flavor = nf.flavor
	r.Frontend.PackageManager = nf.frontendPM
	r.Frontend.PrivateRegistryAuth = nf.privateReg

	r.Docker.Compose = !nf.noCompose
	r.CI.Provider = nf.ci
	r.CI.Test = nf.ciTest && (nf.ci == "github-actions" || changed("ci-test"))
	r.CI.DockerBuildPush = nf.ciDocker && (nf.ci == "github-actions" || changed("ci-docker"))
	r.CI.Registry = nf.registry

	r.Precommit = !nf.noPrecommit
	r.Secrets.Provider = nf.secrets
	r.Docs.Enabled = !nf.noDocs
	r.Docs.Site = nf.docsSite
	return r
}

func runNew(cmd *cobra.Command, args []string) error {
	slug := ""
	if len(args) == 1 {
		slug = args[0]
	}
	fmt.Println(ui.Banner(Version))

	r := recipeFromFlags(cmd, slug)

	if !nf.yes {
		if err := wizard.Run(&r); err != nil {
			if err == huh.ErrUserAborted {
				fmt.Println(ui.Dim("  aborted."))
				return nil
			}
			return err
		}
		ok, err := wizard.Confirm(r)
		if err != nil {
			if err == huh.ErrUserAborted {
				fmt.Println(ui.Dim("  aborted."))
				return nil
			}
			return err
		}
		if !ok {
			fmt.Println(ui.Dim("  aborted."))
			return nil
		}
	}

	if err := r.Validate(); err != nil {
		return err
	}

	files, err := scaffold.Render(r)
	if err != nil {
		return err
	}

	target := filepath.Join(nf.out, r.ProjectSlug)
	plan := scaffold.ComputePlan(files, target)
	if len(plan.Conflicts) > 0 && !nf.force {
		fmt.Println(ui.Failure(fmt.Sprintf("%d file(s) already exist in %s:", len(plan.Conflicts), target)))
		for _, c := range plan.Conflicts {
			fmt.Println("    " + c)
		}
		return fmt.Errorf("aborted — re-run with --force to overwrite")
	}

	if err := scaffold.Write(files, target); err != nil {
		return err
	}
	fmt.Println(ui.Success(fmt.Sprintf("wrote %d files to %s", len(files), target)))

	if err := recipe.WriteManifest(target, Version, r); err != nil {
		return err
	}

	scaffold.RunHooks(target, r, scaffold.HookOptions{
		Git:     !nf.noGit,
		Install: !nf.noInstall,
		Log: func(ok bool, msg string) {
			if ok {
				fmt.Println(ui.Success(msg))
			} else {
				fmt.Println(ui.Warning(msg))
			}
		},
	})

	fmt.Println()
	fmt.Println(ui.Box("Next steps", nextSteps(r)))
	return nil
}

func nextSteps(r recipe.Recipe) []string {
	steps := []string{"cd " + r.ProjectSlug, "just doctor"}
	if r.Docker.Compose {
		steps = append(steps, "just up")
		if r.Database.Alembic {
			steps = append(steps, `just revision "initial schema"`, "just migrate")
		}
	} else {
		steps = append(steps, "just install")
		if r.Database.Alembic {
			steps = append(steps, `just revision "initial schema"`, "just migrate")
		}
		steps = append(steps, "just run")
	}
	steps = append(steps, "", ui.Dim("API docs → http://localhost:8000/api/v1/docs"))
	return steps
}
