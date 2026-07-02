# [[ .ProjectSlug ]]-delivery

GitOps delivery repository for **[[ .ProjectTitle ]]**, deployed to Kubernetes with
Kustomize and ArgoCD across two environments: integration and production.

## Repository structure

```
.
├── base/                     # Namespace, Deployment, Service[[ if .Delivery.Ingress ]], Ingress[[ end ]]
├── intg/                     # Integration overlay
│   ├── argocd-project-intg.yaml
│   ├── argocd-application-intg.yaml
│   ├── kustomization.yaml    # ../base + ../secrets/intg
│   └── patches/              # Image tag[[ if .Delivery.Ingress ]] + hostname[[ end ]] for intg
├── prod/                     # Production overlay (same shape as intg/)
├── secrets/
│   ├── intg/                 # Integration secrets
│   └── prod/                 # Production secrets
└── .gitignore                # Excludes deploy keys and kubeconfigs
```

## Environments

| Environment | Overlay | ArgoCD app                | Updated by                                |
|-------------|---------|---------------------------|-------------------------------------------|
| Integration | `intg/` | `[[ .ProjectSlug ]]-intg` | the application repository's CI, per deploy |
| Production  | `prod/` | `[[ .ProjectSlug ]]-prod` | promoting a vetted tag into `prod/`       |

Both ArgoCD Applications track `main` — environments are separated **per directory**, not
per branch. Both overlays render the `[[ .ProjectSlug ]]` namespace, so run the two
environments on separate clusters (set `destination.server` in each Application), or change
the namespace in one overlay before applying.

## How a deploy happens

1. The application repository's CI builds and pushes
   `[[ .DeliveryRegistryHost ]]/OWNER/[[ .ProjectSlug ]]:<version>`.
2. CI clones this repository and rewrites the image tag in
   `intg/patches/deployment-patch.yaml` — the only file it touches:

   ```bash
   yq -i '(.spec.template.spec.containers[]
       | select(.name == "[[ .ProjectSlug ]]") | .image)
       = "[[ .DeliveryRegistryHost ]]/OWNER/[[ .ProjectSlug ]]:<version>"' \
     intg/patches/deployment-patch.yaml
   ```

3. CI commits and pushes; ArgoCD notices the new commit and syncs integration.
4. To promote, copy the vetted tag into `prod/patches/deployment-patch.yaml` (directly or
   via pull request) and push.

## Push before sync

ArgoCD deploys from the git host, never from your working copy — **nothing syncs until this
repository is pushed and registered in ArgoCD**. The overlays reference `../base` and
`../secrets/<env>` with local relative paths, so they build offline before the first push:

```bash
kubectl kustomize intg/
kubectl kustomize prod/
```

If you prefer pinning each environment to a branch, switch the overlay resources to remote
kustomize refs (see the comments in `intg/kustomization.yaml`). Remote refs resolve over
git, so they only build **after** the repo is pushed — and ArgoCD needs credentials for
them (e.g. an SSH deploy key).

## First-time setup

1. Push this repository and register it in ArgoCD (Settings → Repositories, or a
   declarative repository Secret). For SSH access generate a dedicated deploy key and add
   its public half to the repo's deploy keys — never commit the private key (the
   `.gitignore` already excludes `argocd-*` key files):

   ```bash
   ssh-keygen -t ed25519 -C "argocd-[[ .ProjectSlug ]]" -f argocd-[[ .ProjectSlug ]]
   ```

2. Set the real `repoURL` in `intg/argocd-application-intg.yaml` and
   `prod/argocd-application-prod.yaml` (marked with `TODO`), then:

   ```bash
   kubectl apply -f intg/argocd-project-intg.yaml -f intg/argocd-application-intg.yaml
   kubectl apply -f prod/argocd-project-prod.yaml -f prod/argocd-application-prod.yaml
   ```

3. Create the registry pull secret in the target namespace:

   ```bash
   kubectl create secret docker-registry registry-creds \
     --docker-server=[[ .DeliveryRegistryHost ]] \
     --docker-username=<user> --docker-password=<token> \
     --namespace=[[ .ProjectSlug ]]
   ```
[[ if eq .Delivery.Secrets "infisical" ]]
4. Create the Infisical service-token secret the operator authenticates with:

   ```bash
   kubectl create secret generic infisical-service-token \
     --from-literal=infisicalToken=<service-token> \
     --namespace=[[ .ProjectSlug ]]
   ```

   Then set `spec.hostAPI` in `secrets/*/infisical-secret.yaml` if you self-host Infisical
   (the default points at Infisical Cloud, `https://app.infisical.com`).
[[- else ]]
4. Replace the placeholder values in `secrets/intg/secret.yaml` and
   `secrets/prod/secret.yaml`. Never commit real values in plain text: encrypt them with
   SOPS (ksops / the ArgoCD SOPS plugin) before committing, or drop `secret.yaml` from the
   secrets kustomizations and manage the `[[ .ProjectSlug ]]-secrets` Secret out of band.
   Note that with `selfHeal: true` ArgoCD reverts out-of-band edits to resources it manages.
[[- end ]]
