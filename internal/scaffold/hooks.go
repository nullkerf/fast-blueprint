package scaffold

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"fast-blueprint/internal/recipe"
)

// HookOptions controls post-generation behavior.
type HookOptions struct {
	Git     bool
	Install bool
	Log     func(ok bool, msg string)
}

func have(tool string) bool {
	_, err := exec.LookPath(tool)
	return err == nil
}

func runIn(dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdout = nil
	cmd.Stderr = nil
	return cmd.Run()
}

// RunHooks performs best-effort post-generation steps. Failures never abort
// the scaffold — the project on disk is already complete; hooks are
// conveniences (git init, real .env, dependency install, hook install,
// formatting).
func RunHooks(target string, r recipe.Recipe, opts HookOptions) {
	log := opts.Log
	if log == nil {
		log = func(bool, string) {}
	}

	// Real .env with generated secrets, derived from the rendered example.
	example, err := os.ReadFile(filepath.Join(target, ".env.example"))
	if err == nil {
		envPath := filepath.Join(target, ".env")
		if _, statErr := os.Stat(envPath); os.IsNotExist(statErr) {
			if writeErr := os.WriteFile(envPath, MaterializeEnv(example), 0o600); writeErr == nil {
				log(true, ".env written with generated dev secrets")
			} else {
				log(false, ".env not written: "+writeErr.Error())
			}
		}
	}

	if r.SQLite() {
		_ = os.MkdirAll(filepath.Join(target, "data"), 0o755)
	}

	if opts.Git && have("git") {
		if err := runIn(target, "git", "init", "-q"); err == nil {
			_ = runIn(target, "git", "add", "-A")
			log(true, "git repository initialized")
		} else {
			log(false, "git init failed")
		}
	}

	if opts.Install {
		if have("uv") {
			if err := runIn(target, "uv", "sync"); err == nil {
				log(true, "dependencies installed (uv sync)")
				if err := runIn(target, "uv", "run", "ruff", "format", "."); err == nil {
					log(true, "generated code formatted (ruff)")
				}
				if r.Precommit && opts.Git && have("git") {
					if err := runIn(target, "uv", "run", "pre-commit", "install"); err == nil {
						log(true, "pre-commit hooks installed")
					}
				}
			} else {
				log(false, "uv sync failed — run `just install` manually")
			}
		} else {
			log(false, fmt.Sprintf("uv not found — install it, then run `just install` in %s", target))
		}
	}
}
