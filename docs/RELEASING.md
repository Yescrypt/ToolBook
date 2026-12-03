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
```bash
git tag v0.1.0 && git push origin v0.1.0
```
The `release` workflow builds web + embedded data, five binaries, two `.deb` files, `SHA256SUMS(.sig)`, a GitHub Release,
the apt repository on `gh-pages`, and the `ghcr.io/yescrypt/toolbook` image. Update `CHANGELOG.md` first.

## Local dry run of the pieces
```bash
make build
scripts/build-deb.sh v0.0.0 amd64 ./toolbook /tmp/debs
scripts/make-apt-repo.sh /tmp/debs /tmp/apt -        # '-' skips signing
```
