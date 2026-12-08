# simplek8s-depupd

Creates new branch (and optionally a pull request) when a dependency is updated.

The self-replacing installers of the image pin the sha256 of every artifact
they download, so a version bump also refreshes the `EXPECTED_SHA256`
assignments of each wrapper from the upstream checksum files. Both travel in
the same commit.

## Configuration

The repository to update has no default: it must be given with `--git-url`
or `DEPUPD_GIT_URL`. The same applies to the pull request endpoint
(`--pullrequest-endpoint` / `DEPUPD_PULLREQUEST_ENDPOINT`) and the image
registry for `make publish` (`REGISTRY`).

Credentials are read from environment variables first and, as a fallback,
from the git-ignored `./private` directory:

| Variable | Flag |
| --- | --- |
| `DEPUPD_GIT_URL` | `--git-url` |
| `DEPUPD_GIT_USERNAME` | `--git-username` |
| `DEPUPD_GIT_PASSWORD` | `--git-password` (or file `./private/passwd`) |
| `DEPUPD_GIT_KEYRING_FILENAME` | `--git-keyring-filename` (default `./private/bot.asc`) |
| `DEPUPD_GIT_KEYRING_PASSPHRASE` | `--git-keyring-passphrase` |
| `DEPUPD_PULLREQUEST_ENDPOINT` | `--pullrequest-endpoint` |
| `DEPUPD_API_GITHUB_TOKEN` | `--github-token` |

## Container image

Pushing a `v*` tag runs the `Container image` GitHub Actions workflow
(`.github/workflows/container.yml`): it tests the code and, on success,
publishes a multi-arch (`linux/amd64`, `linux/arm64`) image to GHCR with the
version, `major.minor` and `latest` tags:

```
ghcr.io/simplek8s/simplek8s-depupd:latest
ghcr.io/simplek8s/simplek8s-depupd:<version>
```

The image can also be built and pushed locally with
`make publish REGISTRY=<registry>/<namespace>`.

## License

Licensed under the Apache License, Version 2.0, see [LICENSE](LICENSE).
