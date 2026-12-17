# `panascais/ci-node`

[![GitHub Workflow Status](https://img.shields.io/github/actions/workflow/status/panascais-docker/ci-node/main.yml?branch=master&style=flat-square)](https://github.com/panascais-docker/ci-node/actions?query=workflow%3Amain)
[![Docker Pulls](https://img.shields.io/docker/pulls/panascais/ci-node.svg?style=flat-square)](https://hub.docker.com/r/panascais/ci-node)
[![Docker Stars](https://img.shields.io/docker/stars/panascais/ci-node.svg?style=flat-square)](https://hub.docker.com/r/panascais/ci-node)
[![Docker Image Size](https://img.shields.io/docker/image-size/panascais/ci-node.svg?style=flat-square)](https://hub.docker.com/r/panascais/ci-node)
[![License](https://img.shields.io/github/license/panascais-docker/ci-node.svg?style=flat-square)](https://hub.docker.com/r/panascais/ci-node)

**CI-Node** is a docker image intended to be used in continuous integration services such as [GitLab CI](https://about.gitlab.com/stages-devops-lifecycle/continuous-integration/), [GitHub Actions](https://github.com/features/actions), [Semaphore CI](https://semaphoreci.com) and [Circle CI](https://circleci.com)

| **Tag:** | **Command:**                        | **Node Version:** | **Supported:** | **Labels:**                                                                                                   |
| -------- | ----------------------------------- | ----------------- | -------------- | ------------------------------------------------------------------------------------------------------------- |
| `lts`    | `docker pull panascais/ci-node:lts` | `v26.x.x`         | ✓              | ![Docker Image Size](https://img.shields.io/docker/image-size/panascais/ci-node/lts.svg?style=flat-square)    |
| `latest` | `docker pull panascais/ci-node`     | `v26.x.x`         | ✓              | ![Docker Image Size](https://img.shields.io/docker/image-size/panascais/ci-node/latest.svg?style=flat-square) |
| `26`     | `docker pull panascais/ci-node:26`  | `v26.x.x`         | ✓              | ![Docker Image Size](https://img.shields.io/docker/image-size/panascais/ci-node/26.svg?style=flat-square)     |
| `25`     | `docker pull panascais/ci-node:25`  | `v25.x.x`         | ×              | ![Docker Image Size](https://img.shields.io/docker/image-size/panascais/ci-node/25.svg?style=flat-square)     |
| `24`     | `docker pull panascais/ci-node:24`  | `v24.x.x`         | ✓              | ![Docker Image Size](https://img.shields.io/docker/image-size/panascais/ci-node/24.svg?style=flat-square)     |
| `23`     | `docker pull panascais/ci-node:23`  | `v23.x.x`         | ×              | ![Docker Image Size](https://img.shields.io/docker/image-size/panascais/ci-node/23.svg?style=flat-square)     |
| `22`     | `docker pull panascais/ci-node:22`  | `v22.x.x`         | ✓              | ![Docker Image Size](https://img.shields.io/docker/image-size/panascais/ci-node/22.svg?style=flat-square)     |
| `21`     | `docker pull panascais/ci-node:21`  | `v21.x.x`         | ×              | ![Docker Image Size](https://img.shields.io/docker/image-size/panascais/ci-node/21.svg?style=flat-square)     |
| `20`     | `docker pull panascais/ci-node:20`  | `v20.x.x`         | ×              | ![Docker Image Size](https://img.shields.io/docker/image-size/panascais/ci-node/20.svg?style=flat-square)     |
| `19`     | `docker pull panascais/ci-node:19`  | `v19.x.x`         | ×              | ![Docker Image Size](https://img.shields.io/docker/image-size/panascais/ci-node/19.svg?style=flat-square)     |
| `18`     | `docker pull panascais/ci-node:18`  | `v18.x.x`         | ×              | ![Docker Image Size](https://img.shields.io/docker/image-size/panascais/ci-node/18.svg?style=flat-square)     |
| `17`     | `docker pull panascais/ci-node:17`  | `v17.x.x`         | ×              | ![Docker Image Size](https://img.shields.io/docker/image-size/panascais/ci-node/17.svg?style=flat-square)     |
| `16`     | `docker pull panascais/ci-node:16`  | `v16.x.x`         | ×              | ![Docker Image Size](https://img.shields.io/docker/image-size/panascais/ci-node/16.svg?style=flat-square)     |
| `15`     | `docker pull panascais/ci-node:15`  | `v15.x.x`         | ×              | ![Docker Image Size](https://img.shields.io/docker/image-size/panascais/ci-node/15.svg?style=flat-square)     |
| `14`     | `docker pull panascais/ci-node:14`  | `v14.x.x`         | ×              | ![Docker Image Size](https://img.shields.io/docker/image-size/panascais/ci-node/14.svg?style=flat-square)     |
| `12`     | `docker pull panascais/ci-node:12`  | `v12.x.x`         | ×              | ![Docker Image Size](https://img.shields.io/docker/image-size/panascais/ci-node/12.svg?style=flat-square)     |
| `10`     | `docker pull panascais/ci-node:10`  | `v10.x.x`         | ×              | ![Docker Image Size](https://img.shields.io/docker/image-size/panascais/ci-node/10.svg?style=flat-square)     |
| `8`      | `docker pull panascais/ci-node:8`   | `v8.x.x`          | ×              | ![Docker Image Size](https://img.shields.io/docker/image-size/panascais/ci-node/8.svg?style=flat-square)      |

## Variants

Every line is built on Alpine and on Debian (`debian:trixie-slim`), each from the matching [`panascais/node`](https://github.com/panascais-docker/node) variant. The Alpine images own the unsuffixed tags, as before, and also carry an `-alpine` suffix; the Debian images only carry a `-debian` suffix. `latest` becomes the bare variant name and `latest-<variant>`:

| Alpine                              | Debian                    |
| ----------------------------------- | ------------------------- |
| `26`, `26-alpine`                   | `26-debian`               |
| `26.13`, `26.13-alpine`             | `26.13-debian`            |
| `26.13.1`, `26.13.1-alpine`         | `26.13.1-debian`          |
| `latest`, `alpine`, `latest-alpine` | `debian`, `latest-debian` |
| `lts`, `lts-alpine`                 | `lts-debian`              |

## Included CLIs

| **Name:**    | **GitHub:**                                                                | **npm:**                                                                         |
| ------------ | -------------------------------------------------------------------------- | -------------------------------------------------------------------------------- |
| `docker`     | [github.com/docker/cli](https://github.com/docker/cli)                     | ×                                                                                |
| `fly`        | [github.com/superfly/flyctl](https://github.com/superfly/flyctl)           | ×                                                                                |
| `npm`        | [github.com/npm/cli](https://github.com/npm/cli)                           | [npmjs.com/package/npm](https://www.npmjs.com/package/npm)                       |
| `pnpm`       | [github.com/pnpm/pnpm](https://github.com/pnpm/pnpm)                       | [npmjs.com/package/pnpm](https://www.npmjs.com/package/pnpm)                     |
| `yarn`       | [github.com/yarnpkg/yarn](https://github.com/yarnpkg/yarn)                 | [npmjs.com/package/yarn](https://www.npmjs.com/package/yarn)                     |
| `typescript` | [github.com/microsoft/typescript](https://github.com/microsoft/typescript) | [npmjs.com/package/typescript](https://www.npmjs.com/package/typescript)         |
| `biome`      | [github.com/biomejs/biome](https://github.com/biomejs/biome)               | [npmjs.com/package/@biomejs/biome](https://www.npmjs.com/package/@biomejs/biome) |
| `eslint`     | [github.com/eslint/eslint](https://github.com/eslint/eslint)               | [npmjs.com/package/eslint](https://www.npmjs.com/package/eslint)                 |
| `stylelint`  | [github.com/stylelint/stylelint](https://github.com/stylelint/stylelint)   | [npmjs.com/package/stylelint](https://www.npmjs.com/package/stylelint)           |
| `prettier`   | [github.com/prettier/prettier](https://github.com/prettier/prettier)       | [npmjs.com/package/prettier](https://www.npmjs.com/package/prettier)             |
| `ava`        | [github.com/avajs/ava](https://github.com/avajs/ava)                       | [npmjs.com/package/ava](https://www.npmjs.com/package/ava)                       |
| `babel`      | [github.com/babel/babel](https://github.com/babel/babel)                   | [npmjs.com/package/@babel/cli](https://www.npmjs.com/package/@babel/cli)         |
| `esbuild`    | [github.com/evanw/esbuild](https://github.com/evanw/esbuild)               | [npmjs.com/package/esbuild](https://www.npmjs.com/package/esbuild)               |
| `swc`        | [github.com/swc-project/swc](https://github.com/swc-project/swc)           | [npmjs.com/package/swc](https://www.npmjs.com/package/swc)                       |
| `rspack`     | [github.com/web-infra-dev/rspack](https://github.com/web-infra-dev/rspack) | [npmjs.com/package/rspack](https://www.npmjs.com/package/rspack)                 |
| `turbo`      | [github.com/vercel/turbo](https://github.com/vercel/turbo)                 | [npmjs.com/package/turbo](https://www.npmjs.com/package/turbo)                   |
| `vite`       | [github.com/vitejs/vite](https://github.com/vitejs/vite)                   | [npmjs.com/package/vite](https://www.npmjs.com/package/vite)                     |
| `wrangler`   | [github.com/cloudflare/wrangler2](https://github.com/cloudflare/wrangler2) | [npmjs.com/package/wrangler](https://www.npmjs.com/package/wrangler)             |
| `ts-node`    | [github.com/typestrong/ts-node](https://github.com/typestrong/ts-node)     | [npmjs.com/package/ts-node](https://www.npmjs.com/package/ts-node)               |
| `tsup`       | [github.com/egoist/tsup](https://github.com/egoist/tsup)                   | [npmjs.com/package/tsup](https://www.npmjs.com/package/tsup)                     |
| `zx`         | [github.com/google/zx](https://github.com/google/zx)                       | [npmjs.com/package/zx](https://www.npmjs.com/package/zx)                         |
| `pkg`        | [github.com/yao-pkg/pkg](https://github.com/yao-pkg/pkg)                   | [npmjs.com/package/pkg](https://www.npmjs.com/package/@yao-pkg/pkg)              |
| `rollup`     | [github.com/rollup/rollup](https://github.com/rollup/rollup)               | [npmjs.com/package/rollup](https://www.npmjs.com/package/rollup)                 |
| `knip`       | [github.com/webpro-nl/knip](https://github.com/webpro-nl/knip)             | [npmjs.com/package/knip](https://www.npmjs.com/package/knip)                     |
| `tsx`        | [github.com/privatenumber/tsx](https://github.com/privatenumber/tsx)       | [npmjs.com/package/tsx](https://www.npmjs.com/package/tsx)                       |

`docker` is the client with the `buildx` and `compose` plugins, without a daemon. A job reaches the daemon of its runner through the Docker socket the runner mounts.

## Included Packages

| **Alpine:**                                                                                    | **Debian:**                                                                       |
| ---------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------- |
| [`bash`](https://pkgs.alpinelinux.org/package/edge/main/x86_64/bash)                           | [`bash`](https://packages.debian.org/trixie/bash)                                 |
| [`g++`](https://pkgs.alpinelinux.org/package/edge/main/x86_64/g++)                             | [`g++`](https://packages.debian.org/trixie/g++)                                   |
| [`gcc`](https://pkgs.alpinelinux.org/package/edge/main/x86_64/gcc)                             | [`gcc`](https://packages.debian.org/trixie/gcc)                                   |
| [`git`](https://pkgs.alpinelinux.org/package/edge/main/x86_64/git)                             | [`git`](https://packages.debian.org/trixie/git)                                   |
| [`git-lfs`](https://pkgs.alpinelinux.org/package/edge/community/x86_64/git-lfs)                | [`git-lfs`](https://packages.debian.org/trixie/git-lfs)                           |
| [`openssl`](https://pkgs.alpinelinux.org/package/edge/main/x86_64/openssl)                     | [`openssl`](https://packages.debian.org/trixie/openssl)                           |
| [`openssh-client`](https://pkgs.alpinelinux.org/package/edge/main/x86_64/openssh-client)       | [`openssh-client`](https://packages.debian.org/trixie/openssh-client)             |
| [`ffmpeg`](https://pkgs.alpinelinux.org/package/edge/community/x86_64/ffmpeg)                  | [`ffmpeg`](https://packages.debian.org/trixie/ffmpeg)                             |
| [`gzip`](https://pkgs.alpinelinux.org/package/edge/main/x86_64/gzip)                           | [`gzip`](https://packages.debian.org/trixie/gzip)                                 |
| [`make`](https://pkgs.alpinelinux.org/package/edge/main/x86_64/make)                           | [`make`](https://packages.debian.org/trixie/make)                                 |
| [`python3`](https://pkgs.alpinelinux.org/package/edge/main/x86_64/python3)                     | [`python3`](https://packages.debian.org/trixie/python3)                           |
| [`jo`](https://pkgs.alpinelinux.org/package/edge/community/x86_64/jo)                          | [`jo`](https://packages.debian.org/trixie/jo)                                     |
| [`jq`](https://pkgs.alpinelinux.org/package/edge/main/x86_64/jq)                               | [`jq`](https://packages.debian.org/trixie/jq)                                     |
| [`autoconf`](https://pkgs.alpinelinux.org/package/edge/main/x86_64/autoconf)                   | [`autoconf`](https://packages.debian.org/trixie/autoconf)                         |
| [`automake`](https://pkgs.alpinelinux.org/package/edge/main/x86_64/automake)                   | [`automake`](https://packages.debian.org/trixie/automake)                         |
| [`curl-dev`](https://pkgs.alpinelinux.org/package/edge/main/x86_64/curl-dev)                   | [`libcurl4-openssl-dev`](https://packages.debian.org/trixie/libcurl4-openssl-dev) |
| [`curl`](https://pkgs.alpinelinux.org/package/edge/main/x86_64/curl)                           | [`curl`](https://packages.debian.org/trixie/curl)                                 |
| [`vips`](https://pkgs.alpinelinux.org/package/edge/testing/x86_64/vips)                        | [`libvips42t64`](https://packages.debian.org/trixie/libvips42t64)                 |
| [`libjpeg-turbo-dev`](https://pkgs.alpinelinux.org/package/edge/main/x86_64/libjpeg-turbo-dev) | [`libjpeg62-turbo-dev`](https://packages.debian.org/trixie/libjpeg62-turbo-dev)   |

## Build

Every numeric directory is a line named after its node major version, with a `Dockerfile.alpine` and a `Dockerfile.debian` sharing the line's build context. A build target is `<line>-<variant>`. `configuration/` pins the node release and pnpm major per line, the published [`panascais/node`](https://github.com/panascais-docker/node) `<release>-debian` and `<release>-alpine` digests per target, the Debian and Alpine base images and the `docker` image the client comes from, the `latest` and `lts` aliases, and the bun, deno, flyctl and nub releases with the sha256 digest of each architecture's download in `tools.json`, which pins bun and nub once per libc, `-gnu` for Debian and `-musl` for Alpine.

**Smoke test, build and load node 24 for the local platform:**

```sh
go run ./scripts build 24
go run ./scripts build 24-debian
```

A bare line builds the Alpine variant. Locally the build starts from `ghcr.io/panascais-docker/node/node:<release>-<variant>` in the local image store, so run the same `go run ./scripts build` in a checkout of [`panascais-docker/node`](https://github.com/panascais-docker/node) first to test both images together. `./scripts/build-all-parallel.sh [target...]` builds every target at once in either repository and logs each build to `$TMPDIR/<repository>-builds`.

**Refresh the pins from the node repository (or a local checkout of it) and the newest bun, deno, flyctl and nub releases on GitHub:**

```sh
go run ./scripts update
go run ./scripts update --node ../node/configuration
```

## Publish

GitHub Actions builds and publishes with the shared [toolkit](https://github.com/panascais-docker/toolkit), GHCR first. The node repository starts the `update` workflow right after it publishes, `update` also runs every 6 hours, and `main` runs on every push and weekly.

1. `plan` compares each target's fingerprint with the annotation on the image published to GHCR and lists the stale targets. A manual or weekly scheduled run of `main` forces every target, so the images pick up fixes of their unpinned Alpine and Debian packages.
2. `build` runs the whole matrix at once. It signs in to every registry first, so base image pulls are authenticated, smoke tests the target and pushes it by digest per architecture to GHCR only.
3. `publish` tags the digests as multi-platform images on GHCR. ci-node-internal starts right after it.
4. `mirror` copies every tag from GHCR to Docker Hub and Quay by digest, so the images are identical on all three registries. It only reads from GHCR and skips a tag whose digest already matches, which keeps it clear of the Docker Hub pull quota and repairs a previous mirror on the next run.

Registry requests that fail with a transient error, such as a 429 burst, a 5xx response or a timeout, are retried inside the job. Every build pulls Docker Hub images, BuildKit included, through `mirror.gcr.io` with the toolkit's `setup-builder` action, and falls back to Docker Hub only when the mirror has not cached an image yet.

## pnpm and Docker cache mounts

BuildKit cache mounts speed up rebuilds by reusing downloaded packages between builds. apt (Debian), apk (Alpine) and pnpm use them in this image.

### apt

The apt install layers mount `/var/cache/apt` and `/var/lib/apt/lists` under `ci-node-apt-*-${TARGETARCH}` IDs. The image stage moves Debian's `docker-clean` apt hook aside only for its install, so images built on top keep the stock apt behavior. The `tools` stage downloads bun, deno, flyctl and nub with retries and checks them against the pinned digests. deno only ships glibc builds, so on Debian it runs as is, and on Alpine it is patched to load an isolated glibc copied from distroless.

```dockerfile
RUN --mount=type=cache,id=ci-node-apt-cache-${TARGETARCH},sharing=locked,target=/var/cache/apt \
  --mount=type=cache,id=ci-node-apt-lists-${TARGETARCH},sharing=locked,target=/var/lib/apt/lists \
  mv /etc/apt/apt.conf.d/docker-clean /etc/apt/docker-clean \
  && apt-get update \
  && apt-get install -y --no-install-recommends \
  ...
  && mv /etc/apt/docker-clean /etc/apt/apt.conf.d/docker-clean
```

Alpine's `gcompat`, `libc6-compat`, `musl*` and `linux-headers` have no Debian counterpart to install (`build-essential` brings the kernel headers), and trixie does not package `simdutf`.

### apk

The large apk install layer mounts `/apk/cache` so `.apk` files are reused across builds. Cache IDs include `${TARGETARCH}` so amd64 and arm64 packages do not mix during multi-platform builds. `sharing=locked` avoids races when matrix jobs build in parallel.

```dockerfile
RUN --mount=type=cache,id=ci-node-apk-${TARGETARCH},sharing=locked,target=/apk/cache \
    apk update --cache-dir /apk/cache \
    && apk add --cache-dir /apk/cache --cache-predownload \
    ...
```

Alpine 3.25 ships **apk-tools 3.x**, where `--update` / `-U` means `--cache-max-age 0` (always refetch). Do not use it with cache mounts. Pass 1 writes into `/apk/cache`; when the apk layer re-runs, `--cache-predownload` reuses cached `.apk` files. The mount never lands in the final image.

### pnpm

Node patch tags and the pnpm major come from the base image repository: [`configuration/versions.json`](https://github.com/panascais-docker/node/blob/master/configuration/versions.json) and [`configuration/pnpm.json`](https://github.com/panascais-docker/node/blob/master/configuration/pnpm.json). `go run ./scripts update` pins them in this repository together with the published `-debian` and `-alpine` image digests once both are published, and the build passes `--build-arg NODE_IMAGE=<image@digest>` (the base image in `FROM`) and `--build-arg PNPM_VERSION=<upstream major>`. ci-node does not keep a local pnpm config copy, and it does not reinstall `pnpm@N` in the global package list — every supported base already ships that executable.

**pnpm 10+ (Node 18+):** global binaries live under `$PNPM_HOME/bin`. Every Node 18+ image inherits `PNPM_HOME=/root/.local/share/pnpm`, `/root/.local/share/pnpm/bin` on `PATH`, and `enableGlobalVirtualStore: false` (`/root/.config/pnpm/config.yaml`) from the authoritative base image. pnpm 10 ignores `globalBinDir` in that yaml file and falls back to `PNPM_HOME`, which is not on `PATH` ([pnpm#11205](https://github.com/pnpm/pnpm/issues/11205)). `pnpm config set global-bin-dir /root/.local/share/pnpm/bin` writes the `rc` file those versions read, then install with `pnpm add -g`. Cache-mount the store at `/root/.local/share/pnpm/store`. Without `enableGlobalVirtualStore: false`, a store cache mount can break global CLIs at runtime (ae38d12).

**pnpm 8 and below (Node 17 and older):** single-pass `pnpm i -g` with the store cache-mounted at pnpm’s default path for that image (no `--store-dir` override). Measure with the same `ENV` as the Dockerfile (`pnpm store path`).

Cache IDs are `ci-node-pnpm-${PNPM_VERSION}-${TARGETARCH}` so the pnpm major is not checked in.

| pnpm | Node  | `PNPM_HOME` in ci-node           | `pnpm store path`       | Cache mount `target=`               | Cache id                                     |
| ---- | ----- | -------------------------------- | ----------------------- | ----------------------------------- | -------------------------------------------- |
| 6    | 12    | (none; bins in `/usr/local/bin`) | `/root/.pnpm-store/v3`  | `/root/.pnpm-store`                 | `ci-node-pnpm-${PNPM_VERSION}-${TARGETARCH}` |
| 7–8  | 14–17 | `.../pnpm/bin`                   | `.../pnpm/bin/store/v3` | `/root/.local/share/pnpm/bin/store` | `ci-node-pnpm-${PNPM_VERSION}-${TARGETARCH}` |
| 10+  | 18+   | `/root/.local/share/pnpm`        | `.../pnpm/store/v10`    | `/root/.local/share/pnpm/store`     | `ci-node-pnpm-${PNPM_VERSION}-${TARGETARCH}` |

```dockerfile
# Node 12 (pnpm 6; store at ~/.pnpm-store, global bins in /usr/local/bin)
RUN --mount=type=cache,id=ci-node-pnpm-${PNPM_VERSION}-${TARGETARCH},sharing=locked,target=/root/.pnpm-store \
    packages=" ... " \
    && pnpm i -g $packages

# Node 14–17 (pnpm 7–8)
RUN --mount=type=cache,id=ci-node-pnpm-${PNPM_VERSION}-${TARGETARCH},sharing=locked,target=/root/.local/share/pnpm/bin/store \
    packages=" ... " \
    && mkdir -p /root/.local/share/pnpm/bin \
    && pnpm i -g $packages

# Node 18+ (pnpm 10+; inherit PNPM_HOME/bin PATH and enableGlobalVirtualStore: false from the base node image)
RUN --mount=type=cache,id=ci-node-pnpm-${PNPM_VERSION}-${TARGETARCH},sharing=locked,target=/root/.local/share/pnpm/store \
    packages=" ... " \
    buildable=" --allow-build=... " \
    && mkdir -p /root/.local/share/pnpm/bin \
    && pnpm config set global-bin-dir /root/.local/share/pnpm/bin \
    && pnpm add -g $packages $buildable
```

Mount the parent directory (pnpm creates `v3` / `v10` subdirs inside). `${TARGETARCH}` and `sharing=locked` avoid cross-arch mixing and parallel-build store corruption. Layout commands stay explicit per known pnpm major; a future major is not inferred from the number alone.

When building application images on top of `ci-node`, use a separate project store ([pnpm Docker docs](https://pnpm.io/docker)):

```dockerfile
ENV PNPM_HOME=/pnpm
ENV PATH=${PNPM_HOME}:${PATH}

RUN --mount=type=cache,id=pnpm-${TARGETARCH},sharing=locked,target=/pnpm/store \
    pnpm install --frozen-lockfile
```

`pnpm` itself comes from `/usr/local/bin/pnpm` on the base `node` image.

## Contributors

- Silas Rech [(silas@panascais.net)](mailto:silas@panascais.net)
- Maximilian Schagginger [(max@panascais.net)](mailto:max@panascais.net)

## Contributing

Interested in contributing to **CI-Node**? Contributions are welcome, and are accepted via pull requests. Please [review these guidelines](contributing.md) before submitting any pull requests.

## License

Code licensed under [MIT](license), documentation under [CC BY 3.0](https://creativecommons.org/licenses/by/3.0/).
