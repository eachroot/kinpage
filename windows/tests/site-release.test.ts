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
    const actions: string[][] = [];
    new HTMLRewriter()
      .on(".hero-actions", { element() { actions.push([]); } })
      .on(".hero-actions a:not([role])", {
        element(el) { actions[actions.length - 1].push(el.getAttribute("href") ?? ""); },
      })
      .transform(page);
    expect(actions).toHaveLength(2);
    for (const group of actions) {
      expect(group).toContain(url);
      expect(group.some(href => href.startsWith("https://apps.microsoft.com/detail/9NJ4SKP15ZSD?"))).toBe(true);
      expect(group).toContain("https://github.com/eachroot/kinpage-mobile");
    }
    expect(page).toContain(lang ? "邻页移动端 · Android 源码" : "KinPage Mobile · Android source");
    expect(page).toContain(lang ? "邻页 · KinPage · EachRoot" : "KinPage · EachRoot");
    expect(page).not.toMatch(/puremixlab|Microsoft Store \d|MSIX · \d/);
    expect(page).toContain("Ethna Gateway");
    expect(page).toContain("Ethna DNS");
    expect(page).toContain(`https://kintalk.eachroot.org/${lang ? "zh/" : ""}#guide`);
    expect(page).toContain(`https://kinlink.eachroot.org/${lang ? "zh/" : ""}#guide`);
    expect(page.split(url)).toHaveLength(3);
    expect(page).toContain("Windows x64" + (lang ? " 原生应用" : "") + " · v1.2.3");
    expect(page).toContain((lang ? "点击截图可查看大图" : "Click screenshot to zoom") + " · v1.2.3");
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
