# simplek8s-depupd

Creates new branch (and optionally a pull request) when a dependency is updated.

The self-replacing installers of the image pin the sha256 of every artifact
they download, so a version bump also refreshes the `EXPECTED_SHA256`
assignments of each wrapper from the upstream checksum files. Both travel in
the same commit.

## Configuration

The repository to update has no default: it must be given with `--git-url`
or `BOT_DEPUPD_GIT_URL`. The same applies to the pull request endpoint
(`--pullrequest-endpoint` / `BOT_DEPUPD_PULLREQUEST_ENDPOINT`) and the image
registry for `make publish` (`REGISTRY`).

Credentials are read from environment variables first and, as a fallback,
from the git-ignored `./private` directory:

| Variable | Flag |
| --- | --- |
| `BOT_DEPUPD_GIT_URL` | `--git-url` |
| `BOT_DEPUPD_GIT_USERNAME` | `--git-username` |
| `BOT_DEPUPD_GIT_PASSWORD` | `--git-password` (or file `./private/passwd`) |
| `BOT_DEPUPD_GIT_KEYRING_FILENAME` | `--git-keyring-filename` (default `./private/bot.asc`) |
| `BOT_DEPUPD_GIT_KEYRING_PASSPHRASE` | `--git-keyring-passphrase` |
| `BOT_DEPUPD_PULLREQUEST_ENDPOINT` | `--pullrequest-endpoint` |
| `BOT_DEPUPD_API_GITHUB_TOKEN` | `--github-token` |

## License

Licensed under the Apache License, Version 2.0, see [LICENSE](LICENSE).
