[[- $pm := .Frontend.PackageManager -]]
# Development image: hot-reloading TanStack Start dev server.
# docker compose bind-mounts ./client:/app and keeps /app/node_modules in an
# anonymous volume, so the dependencies installed here stay available.
[[- if eq $pm "bun" ]]
FROM oven/bun:1
[[- else ]]
FROM node:22-slim
[[- end ]]

WORKDIR /app
[[- if eq $pm "pnpm" ]]

RUN corepack enable
[[- end ]]

[[- if eq $pm "bun" ]]
COPY package.json bun.lock* ./
[[- else if eq $pm "pnpm" ]]
COPY package.json pnpm-lock.yaml* ./
[[- else ]]
COPY package.json package-lock.json* ./
[[- end ]]
[[- if .Frontend.PrivateRegistryAuth ]]
COPY .npmrc ./

# The registry token is mounted as a BuildKit secret (compose:
# secrets.registry_token) so it never ends up in an image layer.
RUN --mount=type=secret,id=registry_token \
    sh -c 'NPM_TOKEN=$(cat /run/secrets/registry_token) [[ $pm ]] install'
[[- else ]]

RUN [[ $pm ]] install
[[- end ]]

COPY . .

EXPOSE 3000

CMD ["[[ $pm ]]", "run", "dev"]
