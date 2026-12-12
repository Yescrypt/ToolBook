/*
  ToolBook — https://github.com/Yescrypt/ToolBook
  Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.
*/

const releaseManifest = new URL("release.json", document.currentScript.src);

async function setDownloadLinks() {
  try {
    const response = await fetch(releaseManifest);
    if (!response.ok) return;

    const { tag } = await response.json();
    if (typeof tag !== "string" || !/^v\d+\.\d+\.\d+$/.test(tag)) return;

    const version = tag.slice(1);
    const releases = "https://github.com/Yescrypt/ToolBook/releases/download";
    for (const link of document.querySelectorAll("[data-release-asset]")) {
      link.href = `${releases}/${tag}/toolbook_${version}_${link.dataset.releaseAsset}`;
    }
  } catch {
    // Keep the links to GitHub's latest release when the manifest is unavailable.
  }
}

setDownloadLinks();
