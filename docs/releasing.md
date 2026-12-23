# Releasing

How to publish a Geko release. [Back to the README](../README.md).

Pushing a `v*` tag runs [`release.yml`](../.github/workflows/release.yml):

1. The `release` job runs the tests, then GoReleaser publishes checksummed
   archives for Linux, macOS and Windows on amd64 and arm64 to GitHub Releases.
2. The `image` job builds the Dockerfile for `linux/amd64` and `linux/arm64`
   with the tag as the version and pushes it to `ghcr.io/yunusemrealps/geko`,
   tagged with the release version, its minor series and `latest`.

## Snapshot browser validation

Source CI passes the Linux/amd64 GoReleaser snapshot archive and `checksums.txt`
from `release-snapshot` to the Playwright job. That job checks the archive,
extracts its binary and runs the existing browser harness without another Go
build. `scripts/snapshot-provenance.py` verifies the extracted bytes against the
unique regular `geko` archive member and checks the binary version/architecture.

The `browser-checks` artifact includes `snapshot-provenance.json` beside the
screenshots: archive name/SHA-256, binary SHA-256/version, workflow checkout
commit and `ci_snapshot` scope. Provenance alone does not mean browser tests
passed; use the browser job's actual result. Checksums establish consistency,
not authorship, and the commit field records workflow context rather than an
independent source attestation. Use this helper only with the same trusted CI
build, not arbitrary downloaded executable archives. Output files are never
overwritten.

Run the small contract suite with `python scripts/test-snapshot-provenance.py`.
This snapshot path does not complete published-release, native macOS/ARM64,
package-manager or participant validation. Those remain separate gates.

## Steps

Choose the intended version first; `0.3.1` below is an example, not a scheduled
release. Keep the same value for tagging, downloads and package manifests:

```sh
VERSION=0.3.1
```

1. Check that CI passes on `master`, including the release snapshot job.
2. Move the entries under **Unreleased** in [CHANGELOG.md](../CHANGELOG.md) to a
   section for the version and date. Replace "unreleased" notes in the English
   and Turkish guides with "From vX.Y.Z", and update the documentation baseline
   under `website`, the Action examples and the default version in
   `release-validation.yml`. Commit.
3. Tag and push. The tag is public as soon as it is pushed:

   ```sh
   git tag -a "v$VERSION" -m "Geko v$VERSION"
   git push origin "v$VERSION"
   ```

4. Verify the release:

   ```sh
   gh release view "v$VERSION"
   gh release download "v$VERSION" --pattern 'checksums.txt' --pattern 'geko_*_linux_amd64.tar.gz'
   sha256sum --check --ignore-missing checksums.txt
   docker run --rm "ghcr.io/yunusemrealps/geko:$VERSION" version
   ```

5. Update the Scoop manifest and Homebrew formula from the published
   `checksums.txt`, and commit them:

   ```sh
   python scripts/update-packages.py "$VERSION"
   git add bucket/geko.json Formula/geko.rb
   ```

   Check an installed release locally without publishing or modifying client
   files: `python scripts/release-smoke.py /path/to/geko --version "$VERSION"`.
   This checks version, seeded demo readiness/failure data, referenced asset
   delivery and MCP paths; asset delivery alone is not browser execution.
   The dated [published-release record](benchmarks/2026-11-27-release-validation.md)
   covers Windows/Linux installers and Linux Homebrew for v0.2.0. Native macOS,
   Scoop, ARM64 execution and hosted Action results remain separate unexecuted
   gates in that record. Use the existing
   [release-validation workflow](../.github/workflows/release-validation.yml)
   for those paths and retain each actual result; prepared jobs are not results.

6. Re-record the demo walkthrough with the release binary, and replace the
   screenshots in `docs/media` if the dashboard changed:

   ```sh
   node scripts/record-walkthrough.mjs ./geko docs/media
   ```

7. The first push creates the `geko` package on GitHub as private. Open the
   package settings on GitHub and set its visibility to public, so
   `docker compose pull` works without signing in to ghcr.io.

A failed `image` job leaves the archives published. Fix the cause and re-run
the job from the Actions tab; it pushes the same tags again.
