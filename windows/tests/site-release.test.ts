import { expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { installerFor, renderProductPage } from "../../scripts/site-release";

const base = "https://github.com/eachroot/kinpage/releases";
const name = "kinpage-safe-setup-1.2.3-amd64.exe";
const url = base + "/download/v1.2.3/" + name;
const asset = { name, state: "uploaded", browser_download_url: url, size: 123, digest: "sha256:" + "a".repeat(64) };
const release = {
  tag_name: "v1.2.3", html_url: base + "/tag/v1.2.3", draft: false, prerelease: false,
  published_at: "2025-01-01T00:00:00Z", assets: [asset],
};

test("unpublished, preview, offsite and incomplete installers fail the Pages build", () => {
  for (const change of [
    { draft: true }, { prerelease: true }, { published_at: "" }, { tag_name: "v1.2.3-rc.1" },
    { html_url: "https://example.org" }, { assets: [] }, { assets: [asset, asset] },
  ]) expect(() => installerFor({ ...release, ...change })).toThrow();
  for (const change of [
    { state: "pending" }, { name: "other.exe" }, { size: 0 }, { digest: "" },
    { digest: "sha256:xyz" }, { browser_download_url: "https://example.org/" + name },
  ]) expect(() => installerFor({ ...release, assets: [{ ...asset, ...change }] })).toThrow();
});

for (const lang of ["", "zh"]) {
  test(`site ${lang || "en"} points at a single verified release and all companion products`, () => {
    const src = readFileSync(join(import.meta.dir, "../../site", lang, "index.html"), "utf8");
    const page = renderProductPage(src, release);
    expect(page).toContain(`href="https://docs.eachroot.org/${lang ? "zh/" : ""}start/first-site.html"`);
    expect(page).not.toContain(String.fromCodePoint(0x2197));
    expect(page).toContain("Microsoft Store 0.3.0");
    expect(page).toContain("https://github.com/eachroot/kinpage-mobile");
    expect(page.split(url)).toHaveLength(3);
    expect(page).toContain("v1.2.3");
    expect(page).toContain("SHA-256 " + asset.digest.slice(7));
    expect(page).toContain(release.html_url);
    expect(page).not.toMatch(/Kinpage|Kinpin|\{\{/);
    for (const host of ["", "kinlink.", "kintalk.", "kinpin."]) {
      expect(page).toContain("https://" + host + "eachroot.org/");
    }
    const preview = renderProductPage(src);
    expect(preview).toContain(base + "/latest");
    expect(preview).not.toMatch(/\{\{|\.exe"|SHA-256 [0-9a-f]{64}|\bv\d+\.\d+\.\d+\b/);
  });
}
