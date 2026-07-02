/*
Copyright © 2025 juliencm-dev <hello@juliencm.dev>

Licensed under the MIT License (the "License");
*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

// Version is injected at build time via -ldflags "-X fast-blueprint/cmd.Version=...".
var Version = "dev"

var rootCmd = &cobra.Command{
	Use:   "fast-blueprint",
	Short: "Scaffold production-ready FastAPI backends",
	Long: `fast-blueprint scaffolds production-ready FastAPI projects:
configurable auth (none / api-key / jwt with feature flags), PostgreSQL or
SQLite with alembic migrations, Redis, Docker Compose local stacks, a
justfile task runner, GitHub Actions CI, an optional frontend, and optional
GitOps delivery manifests.`,
	SilenceUsage:  true,
	SilenceErrors: false,
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
