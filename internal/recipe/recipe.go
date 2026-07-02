// Package recipe defines the single source of truth for what a generated
// project contains. The Recipe struct drives the interactive wizard, the
// non-interactive flag surface, and is the data passed to every template.
package recipe

import "strings"

// Recipe is the full configuration for one generated project.
// Field names are part of the template contract: templates reference them
// directly (e.g. [[ .ProjectSlug ]], [[ if .Auth.RefreshTokens ]]).
type Recipe struct {
	ProjectSlug    string `json:"project_slug"`
	ProjectTitle   string `json:"project_title"`
	License        string `json:"license"`         // "mit" | "apache-2.0" | "none"
	PythonVersion  string `json:"python_version"`  // "3.12" | "3.13"
	PackageManager string `json:"package_manager"` // "uv" (poetry planned)

	Database  DatabaseConfig  `json:"database"`
	Cache     CacheConfig     `json:"cache"`
	AdminUIs  AdminUIConfig   `json:"admin_uis"`
	Auth      AuthConfig      `json:"auth"`
	Email     EmailConfig     `json:"email"`
	Frontend  FrontendConfig  `json:"frontend"`
	Docker    DockerConfig    `json:"docker"`
	CI        CIConfig        `json:"ci"`
	Precommit bool            `json:"precommit"`
	Secrets   SecretsConfig   `json:"secrets"`
	Docs      DocsConfig      `json:"docs"`
	Delivery  *DeliveryConfig `json:"delivery,omitempty"`
}

type DatabaseConfig struct {
	Engine  string `json:"engine"` // "postgres" | "sqlite" | "none"
	Alembic bool   `json:"alembic"`
}

type CacheConfig struct {
	Redis bool `json:"redis"`
}

type AdminUIConfig struct {
	PgAdmin    bool `json:"pgadmin"`
	RedisAdmin bool `json:"redisadmin"`
}

type AuthConfig struct {
	Mode              string `json:"mode"` // "none" | "api-key" | "jwt"
	OpenRegistration  bool   `json:"open_registration"`
	RefreshTokens     bool   `json:"refresh_tokens"`
	DeviceTracking    bool   `json:"device_tracking"`
	RedisBlacklist    bool   `json:"redis_blacklist"`
	EmailVerification bool   `json:"email_verification"`
	PasswordReset     bool   `json:"password_reset"`
	SignupGateWebhook bool   `json:"signup_gate_webhook"`
	RateLimiting      bool   `json:"rate_limiting"`
}

type EmailConfig struct {
	Enabled  bool   `json:"enabled"`
	Provider string `json:"provider"` // "smtp"
}

type FrontendConfig struct {
	Enabled             bool   `json:"enabled"`
	Flavor              string `json:"flavor"`          // "vite-react" | "tanstack-start"
	PackageManager      string `json:"package_manager"` // "bun" | "pnpm" | "npm"
	PrivateRegistryAuth bool   `json:"private_registry_auth"`
}

type DockerConfig struct {
	Compose bool `json:"compose"`
}

type CIConfig struct {
	Provider        string `json:"provider"` // "github-actions" | "none"
	Test            bool   `json:"test"`
	DockerBuildPush bool   `json:"docker_build_push"`
	Registry        string `json:"registry"` // "ghcr" | "dockerhub" | "custom"
}

type SecretsConfig struct {
	Provider string `json:"provider"` // "dotenv" | "infisical"
}

type DocsConfig struct {
	Enabled bool `json:"enabled"`
	Site    bool `json:"site"` // false = docs/README.md, true = MkDocs Material skeleton
}

type DeliveryConfig struct {
	Mode     string `json:"mode"`     // "in-repo" | "external-repo"
	Registry string `json:"registry"` // "ghcr" | "dockerhub" | "custom"
	Ingress  bool   `json:"ingress"`
	SSO      bool   `json:"sso"`
	Secrets  string `json:"secrets"` // "plain-k8s-secret" | "infisical"
}

// Default returns a Recipe with sane defaults for the interactive wizard.
func Default() Recipe {
	return Recipe{
		License:        "mit",
		PythonVersion:  "3.13",
		PackageManager: "uv",
		Database:       DatabaseConfig{Engine: "postgres", Alembic: true},
		Cache:          CacheConfig{Redis: false},
		Auth:           AuthConfig{Mode: "jwt", OpenRegistration: true, RefreshTokens: true},
		Email:          EmailConfig{Provider: "smtp"},
		Frontend:       FrontendConfig{Flavor: "vite-react", PackageManager: "bun"},
		Docker:         DockerConfig{Compose: true},
		CI:             CIConfig{Provider: "github-actions", Test: true, Registry: "ghcr"},
		Precommit:      true,
		Secrets:        SecretsConfig{Provider: "dotenv"},
		Docs:           DocsConfig{Enabled: true},
	}
}

// --- Template helper methods (part of the template contract) ---

// HasDB reports whether any database engine is selected.
func (r Recipe) HasDB() bool { return r.Database.Engine == "postgres" || r.Database.Engine == "sqlite" }

// Postgres reports whether the postgres engine is selected.
func (r Recipe) Postgres() bool { return r.Database.Engine == "postgres" }

// SQLite reports whether the sqlite engine is selected.
func (r Recipe) SQLite() bool { return r.Database.Engine == "sqlite" }

// JWT reports whether jwt auth is selected.
func (r Recipe) JWT() bool { return r.Auth.Mode == "jwt" }

// APIKey reports whether api-key auth is selected.
func (r Recipe) APIKey() bool { return r.Auth.Mode == "api-key" }

// HasAuth reports whether any auth mode is selected.
func (r Recipe) HasAuth() bool { return r.Auth.Mode == "api-key" || r.Auth.Mode == "jwt" }

// EmailFlows reports whether any auth email flow is enabled.
func (r Recipe) EmailFlows() bool {
	return r.JWT() && (r.Auth.EmailVerification || r.Auth.PasswordReset)
}

// PackageName is the python-safe distribution name (dashes -> underscores).
func (r Recipe) PackageName() string { return strings.ReplaceAll(r.ProjectSlug, "-", "_") }

// GitHubCI reports whether GitHub Actions CI is enabled at all.
func (r Recipe) GitHubCI() bool {
	return r.CI.Provider == "github-actions" && (r.CI.Test || r.CI.DockerBuildPush)
}

// RegistryHost returns the container registry hostname for CI templates.
func (r Recipe) RegistryHost() string {
	switch r.CI.Registry {
	case "ghcr":
		return "ghcr.io"
	case "dockerhub":
		return "docker.io"
	default:
		return "registry.example.com"
	}
}

// PyShort renders the python version for ruff/mypy targets ("3.13" -> "py313").
func (r Recipe) PyShort() string { return "py" + strings.ReplaceAll(r.PythonVersion, ".", "") }

// DeliveryRegistryHost returns the container registry hostname for delivery
// templates. Safe to call only when Delivery is set.
func (r Recipe) DeliveryRegistryHost() string {
	if r.Delivery == nil {
		return "registry.example.com"
	}
	switch r.Delivery.Registry {
	case "ghcr":
		return "ghcr.io"
	case "dockerhub":
		return "docker.io"
	default:
		return "registry.example.com"
	}
}
