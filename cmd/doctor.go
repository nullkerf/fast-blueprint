package cmd

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"

	"fast-blueprint/internal/ui"
)

type toolCheck struct {
	name    string
	purpose string
	verArgs []string
}

var doctorChecks = []toolCheck{
	{"git", "version control + hooks", []string{"--version"}},
	{"uv", "python dependency management", []string{"--version"}},
	{"just", "task runner in generated projects", []string{"--version"}},
	{"docker", "local compose stacks", []string{"--version"}},
	{"python3", "running outside docker", []string{"--version"}},
	{"bun", "frontend package manager (optional)", []string{"--version"}},
	{"node", "frontend runtime (optional)", []string{"--version"}},
	{"kubectl", "delivery manifests (optional)", []string{"version", "--client"}},
}

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Check that the tools fast-blueprint relies on are installed",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(ui.Banner(Version))
		missing := 0
		for _, c := range doctorChecks {
			path, err := exec.LookPath(c.name)
			if err != nil {
				fmt.Println(ui.Failure(fmt.Sprintf("%-9s %s", c.name, ui.Dim("missing — "+c.purpose))))
				missing++
				continue
			}
			version := ""
			if out, verr := exec.Command(path, c.verArgs...).Output(); verr == nil {
				version = strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
			}
			fmt.Println(ui.Success(fmt.Sprintf("%-9s %s", c.name, ui.Dim(version))))
		}
		fmt.Println()
		if missing == 0 {
			fmt.Println(ui.Success("all tools present"))
		} else {
			fmt.Println(ui.Warning(fmt.Sprintf("%d tool(s) missing — only required ones matter for your recipe", missing)))
		}
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the fast-blueprint version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("fast-blueprint " + Version)
	},
}

func init() {
	rootCmd.AddCommand(doctorCmd)
	rootCmd.AddCommand(versionCmd)
}
