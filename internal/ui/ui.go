// Package ui centralizes terminal styling for the CLI.
package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"fast-blueprint/internal/recipe"
)

var (
	accent  = lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Bold(true)
	dim     = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	good    = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	bad     = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	warn    = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	boxLine = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("39")).
		Padding(0, 2)
)

// Banner prints the tool wordmark.
func Banner(version string) string {
	title := accent.Render("fast-blueprint")
	return fmt.Sprintf("\n  %s %s\n", title, dim.Render("· FastAPI project scaffolder · "+version))
}

// Box wraps lines in a rounded, titled box.
func Box(title string, lines []string) string {
	body := strings.Join(lines, "\n")
	if title != "" {
		body = accent.Render(title) + "\n" + body
	}
	return boxLine.Render(body)
}

// Success formats a one-line success message.
func Success(msg string) string { return good.Render("  ✓ ") + msg }

// Failure formats a one-line failure message.
func Failure(msg string) string { return bad.Render("  ✗ ") + msg }

// Warning formats a one-line warning message.
func Warning(msg string) string { return warn.Render("  ⚠ ") + msg }

// Dim renders secondary text.
func Dim(msg string) string { return dim.Render(msg) }

func onOff(b bool, label string) string {
	if b {
		return label
	}
	return ""
}

func compact(parts ...string) string {
	var kept []string
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	if len(kept) == 0 {
		return "—"
	}
	return strings.Join(kept, ", ")
}

// Summary renders the recipe as a human-checkable box before generation.
func Summary(r recipe.Recipe) string {
	authDetail := r.Auth.Mode
	if r.JWT() {
		authDetail = "jwt (" + compact(
			onOff(r.Auth.OpenRegistration, "registration"),
			onOff(r.Auth.RefreshTokens, "refresh"),
			onOff(r.Auth.DeviceTracking, "devices"),
			onOff(r.Auth.RedisBlacklist, "blacklist"),
			onOff(r.Auth.EmailVerification, "email-verify"),
			onOff(r.Auth.PasswordReset, "pw-reset"),
			onOff(r.Auth.SignupGateWebhook, "signup-gate"),
			onOff(r.Auth.RateLimiting, "rate-limit"),
		) + ")"
	}
	frontend := "no"
	if r.Frontend.Enabled {
		frontend = fmt.Sprintf("%s (%s)", r.Frontend.Flavor, r.Frontend.PackageManager)
	}
	db := r.Database.Engine
	if r.Database.Alembic {
		db += " + alembic"
	}
	ci := "none"
	if r.GitHubCI() {
		ci = "github-actions (" + compact(onOff(r.CI.Test, "test"), onOff(r.CI.DockerBuildPush, "docker->"+r.CI.Registry)) + ")"
	}
	lines := []string{
		fmt.Sprintf("%-12s %s", "project", r.ProjectSlug+" — "+r.ProjectTitle),
		fmt.Sprintf("%-12s python %s · uv · license %s", "runtime", r.PythonVersion, r.License),
		fmt.Sprintf("%-12s %s", "database", db),
		fmt.Sprintf("%-12s %s", "cache", map[bool]string{true: "redis", false: "none"}[r.Cache.Redis]),
		fmt.Sprintf("%-12s %s", "auth", authDetail),
		fmt.Sprintf("%-12s %s", "frontend", frontend),
		fmt.Sprintf("%-12s compose=%v pgadmin=%v redis-admin=%v", "docker", r.Docker.Compose, r.AdminUIs.PgAdmin, r.AdminUIs.RedisAdmin),
		fmt.Sprintf("%-12s %s", "ci", ci),
		fmt.Sprintf("%-12s precommit=%v docs=%v secrets=%s", "extras", r.Precommit, r.Docs.Enabled, r.Secrets.Provider),
	}
	return Box("Recipe", lines)
}
