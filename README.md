# <img src="assets/icon.png" alt="SimpleK8s DepUpd logo" width="32" align="top"> SimpleK8s DepUpd

Updates [SimpleK8s Buildroot](https://github.com/simplek8s/simplek8s-buildroot)
automatically when one of its pinned dependencies is updated.

The tool clones (or opens, fetches and hard-resets) the target repository and
walks its dependency list, comparing every pinned version with the latest
upstream release. For each outdated dependency it:

1. Resolves the upstream checksums **before** touching the worktree, so an
   unreachable checksum aborts the run without leaving a half-updated branch.
2. Creates the branch `<git-new-branch-prefix><dependency>-<version>`
   (e.g. `depupd/helm-3.19.0`) or reuses `--git-branch-to` if given.
3. Bumps the pinned version and refreshes the `EXPECTED_SHA256` assignments of
   the self-replacing installers, so the version and its checksums travel in the
   same commit (`rootfs: upgrade <dependency> to <version>`).
4. Commits as the configured author, optionally GPG-signing the commit.
5. Pushes the branch, sends an [ntfy.sh](https://ntfy.sh) notification and, when
   enabled, opens a Gitea pull request.

A dependency whose commit message already exists in the target branch is
skipped, which makes re-runs idempotent.

## Supported dependencies

| Name                        | Upstream                                |
| --------------------------- | --------------------------------------- |
| `linux-x86_64`, `linux-rpi` | Linux kernel (kernel.org, Raspberry Pi) |
| `containerd`                | `containerd/containerd`                 |
| `runc`                      | `opencontainers/runc`                   |
| `cri-tools`                 | `kubernetes-sigs/cri-tools`             |
| `cni`                       | `containernetworking/plugins`           |
| `moby`                      | `moby/moby`                             |
| `nerdctl`                   | `containerd/nerdctl`                    |
| `k8s`                       | Kubernetes releases (`dl.k8s.io`)       |
| `kubectx`                   | `ahmetb/kubectx`                        |
| `helm`                      | `helm/helm`                             |
| `k9s`                       | `derailed/k9s`                          |
| `stern`                     | `stern/stern`                           |
| `nodectl`                   | `dl.simplek8s.org`                      |

## Quick start

The repository to update has no default: `--git-url` / `DEPUPD_GIT_URL` is
required.

```sh
docker run --rm \
  -v "$PWD/workdir:/home/nonroot/workdir" \
  -e DEPUPD_GIT_URL=https://git.example.org/simplek8s/simplek8s-buildroot.git \
  -e DEPUPD_GIT_USERNAME=simplek8s-depupd \
  -e DEPUPD_GIT_PASSWORD=change-me \
  ghcr.io/simplek8s/simplek8s-depupd:latest
```

The image runs as `nonroot` (uid 65532), so the directory mounted at
`/home/nonroot/workdir` must be writable by that uid
(`mkdir -p workdir && sudo chown 65532 workdir`) unless the container is run
with `--user "$(id -u):$(id -g)"` and a workdir owned by that user.

Or build it locally and run the binary:

```sh
make build
./build/simplek8s-depupd \
  --git-url https://git.example.org/simplek8s/simplek8s-buildroot.git \
  --git-username simplek8s-depupd \
  --git-password change-me
```

Set `DEBUG=true` for debug logs.

## Configuration

Every flag can also be set through its environment variable. Credentials are
read from the environment first and, as a fallback, from the git-ignored
`./private` directory.

### General

| Variable         | Flag        | Default     |
| ---------------- | ----------- | ----------- |
| `DEPUPD_WORKDIR` | `--workdir` | `./workdir` |

### Git

| Variable                          | Flag                         | Default                                            |
| --------------------------------- | ---------------------------- | -------------------------------------------------- |
| `DEPUPD_GIT_URL`                  | `--git-url`                  | _(required)_                                       |
| `DEPUPD_GIT_USERNAME`             | `--git-username`             | `simplek8s-depupd`                                 |
| `DEPUPD_GIT_PASSWORD`             | `--git-password`             | file `./private/passwd`                            |
| `DEPUPD_GIT_SSH_PRIVATE_FILENAME` | `--git-ssh-private-filename` | _(empty: HTTPS with username/password)_            |
| `DEPUPD_GIT_AUTHOR_NAME`          | `--git-author-name`          | `Bot SimpleK8s-DepUpd`                             |
| `DEPUPD_GIT_AUTHOR_EMAIL`         | `--git-author-email`         | `salvador.joseluis+bot.simplek8s-depdup@gmail.com` |
| `DEPUPD_GIT_KEYRING_FILENAME`     | `--git-keyring-filename`     | `./private/bot.asc`                                |
| `DEPUPD_GIT_KEYRING_PASSPHRASE`   | `--git-keyring-passphrase`   | _(empty)_                                          |
| `DEPUPD_GIT_KEYRING_KEYID`        | `--git-keyring-keyid`        | _(empty: first key in the keyring)_                |
| `DEPUPD_GIT_BRANCH_FROM`          | `--git-branch-from`          | `main`                                             |
| `DEPUPD_GIT_BRANCH_TO`            | `--git-branch-to`            | _(empty: one branch per dependency)_               |
| `DEPUPD_GIT_NEW_BRANCH_PREFIX`    | `--git-new-branch-prefix`    | `depupd/`                                          |
| `DEPUPD_GIT_DONOTPUSH`            | `--git-donotpush`            | `false`                                            |

An SSH key in `DEPUPD_GIT_SSH_PRIVATE_FILENAME` is used instead of the
username/password pair when the file exists, with
`DEPUPD_GIT_PASSWORD` as its passphrase. If the keyring file exists, commits
are GPG-signed with the selected key.

### Pull request

| Variable                      | Flag                     | Default                                           |
| ----------------------------- | ------------------------ | ------------------------------------------------- |
| `DEPUPD_PULLREQUEST_TYPE`     | `--pullrequest-type`     | `none` (`none` or `gitea`)                        |
| `DEPUPD_PULLREQUEST_ENDPOINT` | `--pullrequest-endpoint` | _(empty)_, e.g. `https://git.example.org/api/v1/` |

### Notifications (ntfy.sh)

| Variable               | Flag              | Default                                             |
| ---------------------- | ----------------- | --------------------------------------------------- |
| `DEPUPD_NTFY_URL`      | `--ntfy-url`      | _(empty: disabled)_, e.g. `https://ntfy.sh/mytopic` |
| `DEPUPD_NTFY_CLICK`    | `--ntfy-click`    | _(empty)_, e.g. `https://example.org`               |
| `DEPUPD_NTFY_ICON`     | `--ntfy-icon`     | _(empty)_, e.g. `https://simplek8s.org/favicon.png` |
| `DEPUPD_NTFY_PRIORITY` | `--ntfy-priority` | _(empty)_, e.g. `low`                               |
| `DEPUPD_NTFY_TAGS`     | `--ntfy-tags`     | _(empty)_, e.g. `horse,unicorn`                     |

### GitHub API

| Variable                  | Flag             | Default                                      |
| ------------------------- | ---------------- | -------------------------------------------- |
| `DEPUPD_API_GITHUB_TOKEN` | `--github-token` | _(empty: unauthenticated, lower rate limit)_ |

## Container image

Pushing a `v*` tag runs the `Container image` GitHub Actions workflow
(`.github/workflows/container.yml`): it tests the code and, on success, publishes
a multi-arch (`linux/amd64`, `linux/arm64`) image to GHCR with the version,
`major.minor` and `latest` tags:

```
ghcr.io/simplek8s/simplek8s-depupd:latest
ghcr.io/simplek8s/simplek8s-depupd:0.1.0
ghcr.io/simplek8s/simplek8s-depupd:0.1
```

The image can also be built and pushed locally with
`make publish REGISTRY=<registry>/<namespace>`.

## Development

| Target         | Description                                                     |
| -------------- | --------------------------------------------------------------- |
| `make build`   | Build `./build/simplek8s-depupd` (version from `git describe`). |
| `make test`    | Run cyclomatic complexity, spelling and Go tests.               |
| `make cover`   | Generate coverage reports under `./build`.                      |
| `make all`     | `clean`, `test` and `build`.                                    |
| `make publish` | Build and push the multi-arch image.                            |

The binary needs Go 1.27 or newer to build.

## License

Licensed under the Apache License, Version 2.0, see [LICENSE](LICENSE).
