package recipe

import (
	"strings"
	"testing"
)

func valid() Recipe {
	r := Default()
	r.ProjectSlug = "demo-app"
	r.ProjectTitle = "Demo App"
	return r
}

func TestValidRecipePasses(t *testing.T) {
	if err := valid().Validate(); err != nil {
		t.Fatalf("expected valid, got: %v", err)
	}
}

func TestInvalidCombinations(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*Recipe)
		wantSub string
	}{
		{"bad slug", func(r *Recipe) { r.ProjectSlug = "Bad_Slug" }, "slug"},
		{"empty title", func(r *Recipe) { r.ProjectTitle = " " }, "title"},
		{"bad license", func(r *Recipe) { r.License = "gpl" }, "license"},
		{"poetry unsupported", func(r *Recipe) { r.PackageManager = "poetry" }, "not supported"},
		{"bad db", func(r *Recipe) { r.Database.Engine = "mongo" }, "database engine"},
		{"alembic without db", func(r *Recipe) { r.Database = DatabaseConfig{Engine: "none", Alembic: true}; r.Auth.Mode = "none" }, "alembic"},
		{"postgres without alembic", func(r *Recipe) { r.Database.Alembic = false }, "alembic"},
		{"jwt without db", func(r *Recipe) { r.Database = DatabaseConfig{Engine: "none"} }, "jwt auth requires a database"},
		{"devices without refresh", func(r *Recipe) { r.Auth.RefreshTokens = false; r.Auth.DeviceTracking = true }, "device tracking"},
		{"blacklist without redis", func(r *Recipe) { r.Auth.RedisBlacklist = true; r.Cache.Redis = false }, "blacklist"},
		{"email verification without email", func(r *Recipe) { r.Auth.EmailVerification = true; r.Email.Enabled = false }, "email verification"},
		{"signup gate without registration", func(r *Recipe) { r.Auth.OpenRegistration = false; r.Auth.SignupGateWebhook = true }, "signup gate"},
		{"jwt caps on api-key", func(r *Recipe) { r.Auth = AuthConfig{Mode: "api-key", RefreshTokens: true} }, "sub-capabilities"},
		{"pgadmin without compose", func(r *Recipe) { r.AdminUIs.PgAdmin = true; r.Docker.Compose = false }, "pgadmin"},
		{"redisadmin without redis", func(r *Recipe) { r.AdminUIs.RedisAdmin = true }, "redis admin"},
		{"ci jobs without provider", func(r *Recipe) { r.CI = CIConfig{Provider: "none", Test: true} }, "ci jobs"},
		{"frontend bad flavor", func(r *Recipe) { r.Frontend.Enabled = true; r.Frontend.Flavor = "angular" }, "flavor"},
		{"docs site without docs", func(r *Recipe) { r.Docs = DocsConfig{Enabled: false, Site: true} }, "docs site"},
		{"bad delivery mode", func(r *Recipe) { r.Delivery = &DeliveryConfig{Mode: "helm", Registry: "ghcr", Secrets: "infisical"} }, "delivery mode"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := valid()
			tc.mutate(&r)
			err := r.Validate()
			if err == nil {
				t.Fatalf("expected validation error containing %q, got nil", tc.wantSub)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("error %q does not mention %q", err.Error(), tc.wantSub)
			}
		})
	}
}

func TestTitleFromSlug(t *testing.T) {
	cases := map[string]string{
		"my-cool-api": "My Cool Api",
		"a--b":        "A B", // consecutive dashes never yield double spaces
		"solo":        "Solo",
	}
	for slug, want := range cases {
		if got := TitleFromSlug(slug); got != want {
			t.Errorf("TitleFromSlug(%q) = %q, want %q", slug, got, want)
		}
	}
}
