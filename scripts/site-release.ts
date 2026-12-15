// Only release assets published by this repository can become download links.
// Development builds can preview the site offline without claiming a release.
const repo = "https://github.com/eachroot/kinpage";

interface Release {
  draft: boolean;
  prerelease: boolean;
  tag_name: string;
  html_url: string;
  published_at: string;
  assets: { name: string; state: string; browser_download_url: string; digest: string; size: number }[];
}

export function installerFor(release: Release) {
  const tag = release.tag_name;
  const page = `${repo}/releases/tag/${tag}`;
  if (release.draft !== false || release.prerelease !== false || !release.published_at ||
      !/^v[0-9]+\.[0-9]+\.[0-9]+$/.test(tag) || release.html_url !== page) {
    throw new Error("Expected an official stable KinPage release");
  }
  const filename = `kinpage-safe-setup-${tag.slice(1)}-amd64.exe`;
  const url = `${repo}/releases/download/${tag}/${filename}`;
  const matches = release.assets.filter(a => a.name === filename);
  const asset = matches[0];
  if (matches.length !== 1 || asset.state !== "uploaded" || asset.browser_download_url !== url ||
      !(asset.size > 0) || !/^sha256:[0-9a-f]{64}$/.test(asset.digest)) {
    throw new Error("Missing or invalid published Windows x64 installer");
  }
  return { tag, url, page, sha256: asset.digest.slice(7) };
}

export function renderProductPage(html: string, release?: Release) {
  const installer = release && installerFor(release);
  const fallback = repo + "/releases/latest";
  const rendered = html
    .replaceAll("{{RELEASE_LABEL}}", installer ? " · " + installer.tag : "")
    .replaceAll("{{SETUP_URL}}", installer?.url ?? fallback)
    .replaceAll("{{RELEASE_URL}}", installer?.page ?? fallback)
    .replaceAll("{{CHECKSUM}}", installer ? `<code dir="ltr">SHA-256 ${installer.sha256}</code>` : "");
  if (rendered.includes("{{")) throw new Error("Unresolved site template field");
  return rendered;
}
