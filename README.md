# simplek8s-depupd

Creates new branch (and optionally a pull request) when a dependency is updated.

The self-replacing installers of the image pin the sha256 of every artifact
they download, so a version bump also refreshes the `EXPECTED_SHA256`
assignments of each wrapper from the upstream checksum files. Both travel in
the same commit.
