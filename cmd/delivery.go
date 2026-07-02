package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"

	"fast-blueprint/internal/recipe"
	"fast-blueprint/internal/scaffold"
	"fast-blueprint/internal/ui"
)

type deliveryFlags struct {
	yes      bool
	force    bool
	project  string
	out      string
	mode     string
	registry string
	ingress  bool
	sso      bool
	secrets  string
}

var df deliveryFlags

var deliveryCmd = &cobra.Command{
	Use:   "delivery",
	Short: "GitOps delivery scaffolding for an existing project",
}

var deliveryAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add Kustomize + ArgoCD delivery manifests",
	Long: `Reads the fast-blueprint.json manifest of an existing generated project
and scaffolds GitOps delivery manifests: an in-repo delivery/ folder with a
version-bumping deploy workflow, or a separate multi-env delivery repository.`,
	RunE: runDeliveryAdd,
}

func init() {
	f := deliveryAddCmd.Flags()
	f.BoolVarP(&df.yes, "yes", "y", false, "non-interactive: use flags + defaults")
	f.BoolVar(&df.force, "force", false, "overwrite conflicting files")
	f.StringVar(&df.project, "project", ".", "path to the generated project (holds fast-blueprint.json)")
	f.StringVar(&df.out, "out", "", "output dir for external-repo mode (default ../<slug>-delivery)")
	f.StringVar(&df.mode, "mode", "in-repo", "delivery mode: in-repo|external-repo")
	f.StringVar(&df.registry, "registry", "ghcr", "container registry: ghcr|dockerhub|custom")
	f.BoolVar(&df.ingress, "ingress", true, "generate an ingress manifest")
	f.BoolVar(&df.sso, "sso", false, "oauth2-proxy SSO annotations on the ingress")
	f.StringVar(&df.secrets, "secrets", "plain-k8s-secret", "secret source: plain-k8s-secret|infisical")

	deliveryCmd.AddCommand(deliveryAddCmd)
	rootCmd.AddCommand(deliveryCmd)
}

func deliveryWizard(d *recipe.DeliveryConfig) error {
	if err := huh.NewForm(huh.NewGroup(
		huh.NewSelect[string]().
			Title("Delivery mode").
			Options(
				huh.NewOption("In-repo delivery/ folder", "in-repo"),
				huh.NewOption("Separate delivery repository (intg + prod envs)", "external-repo"),
			).
			Value(&d.Mode),
		huh.NewSelect[string]().
			Title("Container registry").
			Options(
				huh.NewOption("GitHub Container Registry (ghcr.io)", "ghcr"),
				huh.NewOption("Docker Hub", "dockerhub"),
				huh.NewOption("Custom", "custom"),
			).
			Value(&d.Registry),
		huh.NewConfirm().Title("Ingress?").Value(&d.Ingress),
	).Title("Delivery")).Run(); err != nil {
		return err
	}
	if d.Ingress {
		if err := huh.NewForm(huh.NewGroup(
			huh.NewConfirm().
				Title("SSO annotations (oauth2-proxy)?").
				Value(&d.SSO),
		)).Run(); err != nil {
			return err
		}
	}
	return huh.NewForm(huh.NewGroup(
		huh.NewSelect[string]().
			Title("Kubernetes secret source").
			Options(
				huh.NewOption("Plain Secret manifest (manage values out of band)", "plain-k8s-secret"),
				huh.NewOption("Infisical operator (InfisicalSecret CRD)", "infisical"),
			).
			Value(&d.Secrets),
	)).Run()
}

func runDeliveryAdd(cmd *cobra.Command, args []string) error {
	fmt.Println(ui.Banner(Version))

	manifest, err := recipe.ReadManifest(df.project)
	if err != nil {
		return err
	}
	r := manifest.Recipe

	d := recipe.DeliveryConfig{
		Mode:     df.mode,
		Registry: df.registry,
		Ingress:  df.ingress,
		SSO:      df.sso,
		Secrets:  df.secrets,
	}
	if !df.yes {
		if err := deliveryWizard(&d); err != nil {
			if err == huh.ErrUserAborted {
				fmt.Println(ui.Dim("  aborted."))
				return nil
			}
			return err
		}
	}
	if !d.Ingress {
		d.SSO = false
	}
	r.Delivery = &d

	files, err := scaffold.RenderDelivery(r)
	if err != nil {
		return err
	}

	target := df.project
	if d.Mode == "external-repo" {
		target = df.out
		if target == "" {
			target = filepath.Join(df.project, "..", r.ProjectSlug+"-delivery")
		}
	}

	plan := scaffold.ComputePlan(files, target)
	if len(plan.Conflicts) > 0 && !df.force {
		fmt.Println(ui.Failure(fmt.Sprintf("%d file(s) already exist in %s:", len(plan.Conflicts), target)))
		for _, c := range plan.Conflicts {
			fmt.Println("    " + c)
		}
		return fmt.Errorf("aborted — re-run with --force to overwrite")
	}
	if err := scaffold.Write(files, target); err != nil {
		return err
	}
	fmt.Println(ui.Success(fmt.Sprintf("wrote %d delivery files to %s", len(files), target)))

	// Record the delivery config back into the project manifest.
	if err := recipe.WriteManifest(df.project, manifest.FastBlueprintVersion, r); err != nil {
		return err
	}

	steps := []string{"review the generated manifests", "set the repoURL placeholders in argocd-*.yaml"}
	if d.Mode == "external-repo" {
		steps = append(steps, "create the "+r.ProjectSlug+"-delivery repository and push")
	} else {
		steps = append(steps, "commit delivery/ + .github/workflows/deploy.yml")
	}
	fmt.Println()
	fmt.Println(ui.Box("Next steps", steps))
	return nil
}
