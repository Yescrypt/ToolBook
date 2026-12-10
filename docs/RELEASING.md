# Releasing ToolBook (maintainer checklist)

One-time setup, then a release is just a tag.

## 1. apt repository key (GPG)
```bash
gpg --quick-gen-key "ToolBook Releases" ed25519 sign never
gpg --armor --export-secret-keys <KEY_ID>    # -> repo secret APT_GPG_PRIVATE_KEY
```
Repo secret `APT_GPG_KEY_ID` = the key id. The workflow signs `InRelease`/`Release.gpg` and publishes
`toolbook.gpg` next to the repository, which is what users trust (`signed-by=`).

## 2. In-app updater key (ed25519)
```bash
openssl genpkey -algorithm ed25519 -out update-key.pem    # -> repo secret UPDATE_SIGNING_KEY (file contents)
```
The release job signs `SHA256SUMS` with it and bakes the public half into the binary
(`-X …/internal/update.PubKeyHex`). Binaries built without it (dev, forks) never offer the one-click update.
Keep the private key out of the repo; losing it only means users fall back to apt / manual download until a new key ships.

## 3. GitHub Pages
Settings → Pages → deploy from branch `gh-pages` (root). The apt repo lives at `https://<user>.github.io/ToolBook/apt`.

## 4. Release

Review the local build, add the tools and upload their icons in ToolBook. Run the following from the repository root after approving the review.

```bash
scripts/publish.sh --wait -m "feat: update the ToolBook library"
```

The script exports the library from the app, validates the data, shows the pending changes and checks the release commit on a clean clone. It pushes `main` and the release tag together after confirmation. The default version is the next patch. Set `TOOLBOOK_DATA_DIR` when the images and tools are in a separate app data folder. `--wait` uses GitHub CLI to follow the workflow and confirm the published release.

The pre-push Playwright tests use system Chromium when available and install Playwright Chromium otherwise. Set `TOOLBOOK_E2E_CHROMIUM` to choose a specific executable.

Add `--include-added-commands` to export new app-created commands for existing tools. Review the tool diffs before confirming publication. Changes to existing commands can be made directly in the repository.

The `release` workflow builds the web assets and library, five binaries, two `.deb` packages and signed checksums. It publishes the GitHub release, the APT repository on `gh-pages` and the `ghcr.io/yescrypt/toolbook` image. Record release notes under `[Unreleased]` before running the script.

## Local dry run of the pieces
```bash
make build
scripts/build-deb.sh v0.0.0 amd64 ./toolbook /tmp/debs
scripts/make-apt-repo.sh /tmp/debs /tmp/apt -        # '-' skips signing
```
