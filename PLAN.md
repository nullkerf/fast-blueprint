# Fast-Blueprint — Implementation Plan

Status: draft v1 (approved decisions below baked in). Owner: solo/personal tool.
Source material: `fast-blueprint` (this repo, current state), plus pattern-mining of
`calculus-buddy`, `teacher-craft-api`, `eduqlasse-domain-whitelist-api`, and
`eduqlasse-delivery-template`. **Every org-specific name, registry, bot, and
convention from those four repos has been stripped.** This plan extracts the
*generic, reusable shape* of what they do, not their specifics.

## 0. Decisions already made (do not re-litigate)

| Fork | Decision |
|---|---|
| Language/runtime | Go + Cobra. Single static binary, no runtime dependency for end users. |
| Interactive UI | Charm stack: `huh` (forms/wizard), `lipgloss` (styling), `glamour` (rendering the final summary/next-steps as markdown), `bubbles/spinner` (long-running steps). |
| Scope per run | Backend (FastAPI) is always scaffolded. Frontend is an optional toggle, not a separate tool. |
| Auth | One configurable module with feature flags (not fixed tiers) — none / api-key / jwt, each jwt sub-capability opt-in independently. |
| Task runner | **Just only.** No Makefile output, ever. Existing Makefile-based repos are legacy, not a target. |
| Delivery/GitOps | Absorbed as an optional final step (`fast-blueprint delivery add`), generic — no org, no specific SaaS branding baked in as a requirement. |
| Audience | Generic/OSS personal framework. Zero references to any specific company, org, package registry, or bot identity anywhere in defaults or docs. |

## 1. What we're keeping from the current repo

- The Cobra skeleton (`main.go`, `cmd/root.go`) — gets real subcommands, but the
  wiring stays.
- The general shape of `templates/base/server/` (routes → services → db →
  exceptions → utils layering) as the starting point for the **base** template
  layer — it already matches the layering independently converged on by all
  three real FastAPI repos we analyzed, so it's a validated pattern, not a
  guess.
- `templates/docker/docker-compose.template` and its `{PROJECT_NAME}`
  placeholder convention — generalized into the fragment-merge engine (§4).
- Go module name, license, CI/pre-commit/sonar scaffolding for the CLI's own
  repo hygiene.

Everything else in `templates/` (the empty `features/`, `ci/`, `database/`,
`env/` directories) was clearly a planned-but-never-filled layout for exactly
this kind of feature system — this plan finally defines what goes in them.

## 2. Architecture overview

```mermaid
flowchart LR
    subgraph CLI[fast-blueprint binary]
        A[cmd/new.go] --> B[internal/recipe\nwizard + validation]
        B --> C[Recipe struct]
        C --> D[internal/scaffold\nplan/write engine]
        D --> E[embed.FS templates/**]
        D --> F[Recipe-conditional\nGo templates]
        D --> G[YAML fragment\ndeep-merge]
        D --> H[plan(): dry-run,\nconflict detection]
        H -->|no conflicts or --force| I[write(): atomic fs writes]
        I --> J[post-gen hooks:\ngit init, uv sync,\nruff format, pre-commit install]
    end
    C -.same Recipe shape.-> K[cmd/delivery.go\ndelivery add]
    K --> D
```

**One composition model, applied consistently to every artifact type.** This
is the single idea the whole tool is built on, generalized from what
`eduqlasse-delivery-template`'s `scaffold.js` did well (plan/write split,
dry-run conflicts) and fixing what it did fragilely (in-content `__IF__`
marker regexes that break on binary files / can silently produce blank
YAML documents):

1. Every optional capability ("feature") owns a **self-contained directory**
   under `templates/<category>/<feature>/` that mirrors the target project's
   file tree. Enabling a feature means overlaying its files onto the base
   tree — no marker-scanning, no conditional regions inside unrelated files.
2. Where a single file legitimately needs to vary by feature (an app factory
   that conditionally registers routers, a `config.py` whose field set
   depends on what's enabled), that file is a genuine `text/template` file
   with a typed `Recipe` struct as its data — no untyped string flags, no
   marker DSL. Names must match Go struct fields, so a typo is a compile-time
   `template: ... no such field` error, not a silently-skipped block.
3. Where two features must both contribute to *one generated artifact* that
   isn't naturally file-per-feature (docker-compose.yml, pyproject.toml
   dependency list, the Justfile, kustomization.yaml), that artifact is
   **assembled from typed fragments in Go code**, not text-spliced:
   - YAML artifacts (compose, kustomize) → each feature contributes a Go
     struct/map fragment, merged with `gopkg.in/yaml.v3` node merging, then
     marshaled once. Guarantees valid YAML by construction.
   - `pyproject.toml` → each feature contributes `{name, version}` dependency
     entries to a `[]Dependency` slice; one template renders the final file.
   - `justfile` → each feature contributes named recipe blocks (already
     plain text, order-stable, no merge needed — just conditional inclusion
     of whole recipes).
4. **Plan before write.** Every `new`/`delivery add` invocation first computes
   the full `{path, content}` set in memory, diffs it against the target
   directory, and refuses to touch anything if there's a conflict — unless
   `--force`. This is a direct, worthwhile port of `scaffold.js`'s
   `plan()`/`write()` split.

## 3. The `Recipe` config schema

This is the single source of truth — it drives the interactive wizard's
questions, the `--flag` surface for non-interactive mode, and the data fed to
every template. One struct, one place, matching the "registries are data"
lesson from `eduqlasse-delivery-template`'s `TEMPLATES`/`SERVICES` objects,
but typed.

```go
type Recipe struct {
    ProjectSlug  string // ^[a-z][a-z0-9-]*$, used for dirs, container/network names
    ProjectTitle string // human title, defaults to Title-Cased slug
    License      string // "mit" | "apache-2.0" | "none"
    PythonVersion string // "3.12" | "3.13"
    PackageManager string // "uv" | "poetry"   (uv is the interactive default)

    Database DatabaseConfig {
        Engine string // "postgres" | "sqlite" | "none"
        Alembic bool  // migrations scaffolding; forced true if Engine=postgres
    }
    Cache struct {
        Redis bool
    }
    AdminUIs struct {
        PgAdmin    bool // requires Database.Engine=postgres + Docker.Compose
        RedisAdmin bool // requires Cache.Redis + Docker.Compose
    }

    Auth AuthConfig {
        Mode              string // "none" | "api-key" | "jwt"
        OpenRegistration  bool   // jwt only: expose POST /auth/register
        RefreshTokens     bool   // jwt only: rotating refresh + httpOnly cookie
        DeviceTracking    bool   // requires RefreshTokens
        RedisBlacklist    bool   // requires Cache.Redis; logout blacklist + user cache
        EmailVerification bool   // requires Email.Enabled
        PasswordReset     bool   // requires Email.Enabled
        SignupGateWebhook bool   // generic external allow/deny hook, fail-closed
        RateLimiting      bool   // login/register throttling (in-memory or Redis-backed)
    }
    Email struct {
        Enabled  bool
        Provider string // "smtp" (fastapi-mail) — extensible later
    }

    Frontend FrontendConfig {
        Enabled        bool
        Flavor         string // "vite-react" | "tanstack-start"
        PackageManager string // "bun" | "pnpm" | "npm"
        PrivateRegistryAuth bool // generic <SCOPE>+GITHUB_TOKEN build-secret pattern, off by default
    }

    Docker struct {
        Compose bool // if false, no docker-compose.yml at all (bare "run with uv/poetry" project)
    }

    CI struct {
        Provider        string // "github-actions" | "none"
        Test            bool   // lint + typecheck + pytest workflow
        DockerBuildPush bool   // build+push image workflow
        Registry        string // "ghcr" | "dockerhub" | "custom"
    }
    Precommit bool

    Secrets struct {
        Provider string // "dotenv" | "infisical"   (dotenv default; .env.example always checked in either way)
    }

    Docs struct {
        Enabled bool
        Site    bool // false = single docs/README.md; true = MkDocs Material skeleton
    }

    Delivery *DeliveryConfig // nil unless `delivery add` is run
}

type DeliveryConfig struct {
    Mode     string // "in-repo" | "external-repo"
    Registry string // "ghcr" | "dockerhub" | "custom"
    Ingress  bool
    SSO      bool   // generic oauth2-proxy annotation toggle, no vendor assumed
    Secrets  string // "plain-k8s-secret" | "infisical"
}
```

Validation rules (enforced identically in interactive and `--yes` modes, same
lesson as `validateName()`/`validateService()` in `eduqlasse-delivery-template`):
slug regex, `DeviceTracking` requires `RefreshTokens`, `RedisBlacklist` and
`AdminUIs.RedisAdmin` require `Cache.Redis`, `EmailVerification`/`PasswordReset`
require `Email.Enabled`, `AdminUIs.PgAdmin` requires `Database.Engine=postgres`,
`Frontend.Flavor` only meaningful if `Frontend.Enabled`. Invalid combinations
are a validation error, not a silently-ignored flag.

## 4. CLI surface

```
fast-blueprint new [name] [flags]      # interactive by default; --yes for CI/scripting
fast-blueprint delivery add [flags]    # optional, run inside an existing generated project
fast-blueprint doctor                  # checks docker/uv/bun/just on PATH, versions
fast-blueprint version
```

`new` interactive flow (huh form, grouped into pages so it doesn't feel like
one giant questionnaire):

1. **Identity** — project slug, title, license.
2. **Runtime** — Python version, package manager (uv/poetry).
3. **Data** — database engine, Redis cache, admin UIs (shown only if relevant
   services are selected).
4. **Auth** — mode, then a multiselect of jwt sub-capabilities (only shown if
   mode=jwt), each with a one-line description of the tradeoff (mirrors
   `huh.NewMultiSelect` with `.Description()`).
5. **Frontend** — enabled?, flavor, package manager (skipped entirely if
   disabled).
6. **Infra** — docker compose on/off, CI provider + test/build-push, Justfile
   is implicit (always on), pre-commit on/off, secrets provider, docs.
7. **Confirm** — `glamour`-rendered summary of the whole Recipe + a
   `lipgloss` box, final y/N.

Every question maps 1:1 to a flag (`--db postgres`, `--auth jwt`, `--jwt-refresh`,
`--no-jwt-refresh`, `--frontend`, `--frontend-flavor vite-react`, …) exactly
like `eduqlasse-delivery-template`'s parity between prompts and flags — `--yes`
requires every semantically-required flag to already resolve (validated, not
defaulted silently) or the command fails with the specific missing flag named.

Post-generation hook sequence (spinner per step, matches the setup.sh scripts'
intent but data-driven instead of hardcoded): `git init && git add -A`, write
`.env` from `.env.example` with generated dev secrets (random `AUTH_SECRET`,
random Postgres/Redis passwords) if `Docker.Compose`, `uv sync` /
`poetry install`, `pre-commit install` if enabled, `ruff format .`, print the
next-steps box (`just setup`, `just up`, service URLs).

## 5. Generated project anatomy

### 5.1 Always present (base layer)

```
<slug>/
  server/
    __init__.py        # create_app(): FastAPI(...), register_middlewares, register_exceptions,
                        # conditional router includes, lifespan (conditional cache init)
    __main__.py         # uvicorn.run("server.__main__:app", ...)
    config.py           # pydantic-settings Settings — fields conditional on Recipe
    middlewares.py       # CORS + TrustedHost always; gzip added (gap fix, see §9)
    routes/
      __init__.py
      health.py          # always open, no auth dependency — k8s-probe friendly
    services/
    db/                  # only if Database.Engine != "none"
    exceptions/
      base.py            # ServerException
      __init__.py        # register_exceptions(app): declarative {exc: {status,detail,headers}} registry
    utils/
      __init__.py        # cuid(), nowutc()
  tests/
    conftest.py           # env-var bootstrap before importing server (async fixtures)
    test_health.py
  pyproject.toml           # assembled from feature dependency contributions
  .env.example              # ALWAYS checked in — fixes the "no committed template" gap
                             # seen in every real repo analyzed
  .gitignore
  README.md                 # generated: quickstart matches the actual enabled features
  LICENSE                   # or omitted
  justfile
  .pre-commit-config.yaml   # if enabled
```

### 5.2 Conditional layers (directories overlaid iff selected)

| Feature | Adds |
|---|---|
| `Database.Engine=postgres` | `server/db/__init__.py` (async engine/session), `alembic.ini`, `migrations/env.py` (async), `migrations/script.py.mako`, `volumes/postgres` compose fragment |
| `Database.Engine=sqlite` | lightweight sync/async sqlite engine module, no alembic by default (opt-in) |
| `Cache.Redis` | `server/cache.py` (init/close/get_cache), compose fragment, redisadmin fragment if selected |
| `Auth.Mode=api-key` | `server/services/dependencies.py::require_api_key`, `exceptions/auth.py::InvalidApiKeyException` |
| `Auth.Mode=jwt` (base) | `server/db/auth/schema.py` (User), `dao.py`, `services/auth/` (service, dependencies, `utils/security/{password.py,tokens.py}`), `routes/auth.py` (`/login`, `/me`) |
| `+RefreshTokens` | adds `RefreshToken` table+DAO, refresh cookie flow, `/auth/refresh`, rotation-on-refresh |
| `+DeviceTracking` | adds `Device` table, `DeviceManager`, device-bound refresh tokens, `/auth/devices` |
| `+RedisBlacklist` | logout blacklist key, read-through user cache on `get_current_user` |
| `+EmailVerification`/`+PasswordReset` | `ValidationToken` table, `services/email/`, generic HTML email templates, `/auth/account-activation/{token}`, `/auth/reset-password*` |
| `+SignupGateWebhook` | `services/auth/signup_gate.py` — generic `SignupGate` interface + HTTP impl, no-op unless 2 env vars set, fails closed |
| `+RateLimiting` | slowapi (in-memory) or Redis token-bucket (if `Cache.Redis`) on `/auth/login`+`/auth/register` — this is a **deliberate gap-fix**: none of the 3 analyzed repos had any rate limiting on auth endpoints |
| `Frontend.Enabled` | `client/` tree per flavor (§5.3), wired to backend via `API_PREFIX` build arg |
| `Docker.Compose` | `docker-compose.yml` assembled from fragments, `volumes/.env` generator, `Dockerfile`(s) |
| `CI.Test` | `.github/workflows/test.yml` |
| `CI.DockerBuildPush` | `.github/workflows/docker-build.yml` |
| `Docs.Enabled` | `docs/README.md` or full MkDocs Material skeleton if `Docs.Site` |

### 5.3 Frontend flavors

- **vite-react** (default, simple tier): Vite + React 19 + TS + TanStack
  Query + Tailwind, axios client pre-wired to `VITE_API_PREFIX`, nginx-alpine
  prod Dockerfile — a clean, generic version of `calculus-buddy`'s client
  with the private-package dependency removed.
- **tanstack-start** (SSR tier): TanStack Start, Bun runtime,
  nginx+supervisord two-process prod container (assets via nginx, SSR via
  Bun) — generic version of `teacher-craft-api`'s client.
- `PrivateRegistryAuth`: if on, adds `.npmrc` template with a placeholder
  `<SCOPE>` + `GITHUB_TOKEN`-authed registry, threaded through `setup`/CI/
  Dockerfiles via BuildKit `--secret` — purely mechanical, no org baked in.

## 6. Docker Compose composition (concrete mechanism)

Each infra feature owns a Go value implementing:

```go
type ComposeFragment interface {
    Services(r Recipe) map[string]any   // keyed by service name, merged into `services:`
    Volumes(r Recipe) map[string]any
    EnvVars(r Recipe) map[string]string // written into generated volumes/.env
}
```

`internal/scaffold/compose.go` collects fragments for every enabled feature in
a fixed order (backend → frontend → postgres → redis → pgadmin → redisadmin →
migrate-profile), deep-merges into one `map[string]any` via `yaml.v3`, and
marshals a single `docker-compose.yml` — no `{PROJECT_NAME}` sed step at
runtime; the slug is baked in at generation time as a normal template value.
`volumes/.env` is generated the same way `setup.sh` did, but from Go code with
randomly generated dev credentials instead of hardcoded `dev`/`123`.

The one-shot `migrate` service (profile-gated, never runs on plain `up`) is
kept — it's a good pattern, present in every Postgres-backed repo analyzed.

## 7. Justfile design

Always-on recipes: `setup`, `install`, `up`, `down`, `restart`, `logs`,
`log SERVICE`, `test`, `coverage`, `lint`, `format`, `typecheck`, `doctor`.

Conditionally appended recipe blocks (plain text append, no merge needed):
`migrate`, `revision MSG`, `seed`, `db-clean` (guarded confirmation prompt,
ported from the Makefiles' `db-clean`/`nuke` targets) if Postgres+Alembic;
`test-client`, `lint-client`, `format-client` if frontend enabled; `nuke` if
`Docker.Compose`.

`just doctor` is a new recipe (not present in any analyzed repo) that checks
required tools on PATH (`docker`, package manager, `just` itself, `bun`/`npm`
if frontend) and prints actionable install instructions — directly answers
the ad hoc, inconsistent prerequisite-checking seen scattered across the
various `setup.sh` scripts (Poetry auto-install branches, GITHUB_TOKEN
prompts, `realpath` shims).

## 8. CI (GitHub Actions), generic

- `test.yml`: PR-triggered, `ruff check` + `ruff format --check` + `mypy` +
  `pytest --cov` (uploads coverage artifact); a second job for
  `test-client`/`lint-client` if frontend enabled. No SonarCloud, no
  org-specific reusable actions — plain, self-contained steps only. Users who
  want SonarCloud/Codecov add it themselves; it's not a generic default.
- `docker-build.yml` (opt-in): builds+pushes on tag/push-to-main, to whichever
  `CI.Registry` was chosen; auth via plain `${{ secrets.REGISTRY_TOKEN }}` —
  no GitHub App bot, no auto-version-bump-and-PR machinery (that's a
  legitimate pattern but it's a *deployment policy* choice, not something a
  generic scaffolder should default to).
- `.pre-commit-config.yaml`: `ruff-format` **and** `ruff-check` (gap-fix — every
  analyzed repo had format-only, no lint gate at commit time), `prettier` if
  frontend enabled.

## 9. Deliberate gap-fixes vs. the analyzed repos

Called out explicitly so they're reviewed, not silently smuggled in:

1. **No committed `.env.example` existed in any of the 3 real backend repos**
   (onboarding relied on Infisical export or tribal knowledge). Generated
   projects always ship one, reflecting exactly the enabled feature's env
   vars.
2. **No rate limiting anywhere** in any analyzed repo's auth routes. Optional
   `Auth.RateLimiting` feature added.
3. **Pre-commit was format-only**, never lint, in every repo. Default
   pre-commit config adds `ruff check`.
4. **`teacher-craft-api` had a hardcoded `application_name="calculus_buddy"`**
   leftover from copy-paste cloning — the entire point of templated
   generation (typed `Recipe` values, not clone-and-sed) structurally
   prevents this class of bug.
5. **No prerequisite-tool checking** beyond ad hoc bash checks in `setup.sh`
   → `just doctor`.
6. **Domain-whitelist's signup gate was hardcoded to one company's
   microservice** → generalized to a `SignupGate` interface with a generic
   HTTP implementation, off by default.

## 10. Delivery module (`fast-blueprint delivery add`)

Genericized port of `eduqlasse-delivery-template`'s engine, run against an
already-scaffolded project (reads its `fast-blueprint.json` recipe manifest —
see §11 — for name/registry context so the user isn't re-asked everything).

- Same `in-repo` (`delivery/`) vs `external-repo` (`<slug>-delivery`) modes.
- Kustomize base (namespace/deployment/service/ingress) + ArgoCD
  Application/AppProject, generic `registry/<slug>:TAG` image reference
  (no org-prefix-stripping logic — that was purely an artifact of one org's
  GHCR naming quirk).
- Secrets: plain K8s `Secret` by default; `Infisical` CRD as an opt-in
  (Infisical itself is a legitimate open tool, not org-specific — kept as a
  choice, not a default).
- CI counterpart (`ci-cd.yml`): version bump (simple `bump2version`-style
  patch bump of a `VERSION` file, no bot identity assumed) + image build/push
  + `yq`-patch of `delivery/patches/deployment-patch.yaml` — same mechanism,
  generic auth.
- Reuses the exact `plan()`/`write()`/conflict-gate engine from `new` — this
  is precisely why the composition model in §2 is shared infrastructure, not
  duplicated per-command.

## 11. `fast-blueprint.json` manifest

Every generated project gets a small checked-in manifest recording the exact
`Recipe` used to generate it (fast-blueprint version, all resolved flags).
Purpose: `delivery add` reads it instead of re-asking identity questions, and
it's the foundation for a **future** `fast-blueprint add <feature>` command
(retrofit a feature into an existing project) — explicitly out of scope for
v1, but the layered/overlay architecture in §2 is chosen partly *because* it
makes that command tractable later without a rewrite.

## 12. Testing strategy for the CLI itself

- Unit tests for `internal/recipe` validation rules (every invalid
  combination in §3 must be rejected with a specific error).
- Golden-file tests in `internal/scaffold`: a fixed matrix of representative
  recipes (minimal-bare, postgres+redis+full-jwt+frontend, api-key
  microservice no-docker, sqlite+jwt-base no-cache) rendered to a temp dir and
  diffed against committed fixtures under `testdata/golden/<case>/`; a
  `-update` flag regenerates fixtures deliberately.
- **Integration smoke test** (CI only, matrix over the same recipe set): run
  the actual binary against each recipe in a temp dir, then run
  `uv run ruff check .`, `uv run mypy server`, `uv run pytest` inside the
  generated project — proves generated code isn't just textually plausible
  but actually imports, type-checks, and passes its own tests. This is the
  check that would have caught the `application_name` copy-paste class of bug
  and any template-produced syntax error.
- If `Docker.Compose` is set for a smoke-tested recipe, additionally run
  `docker compose config` (validates the assembled YAML without starting
  anything) in CI.

## 13. Phased roadmap

| Phase | Deliverable |
|---|---|
| 0 | `internal/recipe`, `internal/scaffold` engine (plan/write/merge/conflict), embed.FS wiring, golden-test harness. No features yet — proves the plumbing on an empty base template. |
| 1 | Base layer only: health route, config, exceptions, pyproject (uv), `.env.example`, README generation, LICENSE picker. `new` wizard pages 1–2. |
| 2 | Database (postgres+sqlite) + Alembic + Cache (redis). Wizard page 3. |
| 3 | Auth module, all sub-capabilities from §5.2, including the rate-limiting and signup-gate gap-fixes. Wizard page 4. This is the largest phase — sequence it as: mode=none/api-key → jwt base → refresh → devices → redis-blacklist → email flows → signup-gate → rate-limiting, each independently golden-tested before the next. |
| 4 | Docker Compose fragment engine + Dockerfiles + `volumes/.env` generation. |
| 5 | Justfile composition + `just doctor`. |
| 6 | Frontend toggle: vite-react flavor first, then tanstack-start, then private-registry-auth option. |
| 7 | CI workflows + pre-commit. |
| 8 | Delivery module (`delivery add`) + `fast-blueprint.json` manifest. |
| 9 | Docs feature (MkDocs option), release engineering (goreleaser + Homebrew tap), README rewrite, full smoke-test matrix in the CLI's own CI. |

## 14. Open items requiring a follow-up decision (not blocking Phase 0–2)

- Exact default Postgres/SQLAlchemy driver versions to pin — defer to
  "latest stable at time of each phase's implementation" rather than
  freezing now.
- Whether `poetry` support in Phase 1 ships day one or is deferred behind
  `uv`-only until Phase 3+ (recommendation: ship `uv`-only first, add
  `poetry` once the template-authoring pattern is proven, since duplicating
  every template for two package managers doubles authoring cost for
  marginal early value).
- MkDocs vs. plain markdown as the only docs option (Phase 9, low priority).
