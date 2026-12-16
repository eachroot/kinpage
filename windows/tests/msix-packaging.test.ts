import { expect, test } from "bun:test";
import { existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";

const windowsDir = resolve(import.meta.dir, "..");
const testScratchRoot = resolve(windowsDir, ".mygo/msix-tests");
const msixScript = resolve(windowsDir, "scripts/build-msix.ps1");
const msixConfigPath = resolve(windowsDir, "msix/msix.config.json");
const msixTemplatePath = resolve(windowsDir, "msix/AppxManifest.template.xml");
const releaseJsonPath = resolve(windowsDir, "release.json");

// Verified against the signed Store installation and the original 0.2.0 MSIX.
// Keep these expectations independent of the configuration being tested.
const storeIdentity = {
  packageName: "puremixai.KinPage",
  publisher: "CN=70D68E0B-77E2-4210-AD12-95D8EE0C5AA0",
  publisherDisplayName: "PureMixLab",
  applicationId: "Kinpage",
  executable: "Kinpage.exe",
};

const requiredPayloadFiles = [
  "KinPage.exe",
  "ipfs.exe",
  "icon.png",
  "kubo-LICENSE.txt",
  "kubo-LICENSE-MIT.txt",
  "kubo-LICENSE-APACHE.txt",
  "LICENSE-PLANET.txt",
  "THIRD-PARTY-NOTICES.txt",
  "KUBO-BUILDINFO.txt",
  "KUBO-DEPENDENCY-LICENSES.txt",
];

const expectedAssets = [
  "StoreLogo.png",
  "Square44x44Logo.png",
  "Square44x44Logo.targetsize-48.png",
  "Square44x44Logo.targetsize-48_altform-unplated.png",
  "SmallTile.png",
  "Square150x150Logo.png",
  "Wide310x150Logo.png",
  "LargeTile.png",
  "SplashScreen.png",
];

function makeTempDir(prefix: string): string {
  mkdirSync(testScratchRoot, { recursive: true });
  return mkdtempSync(join(testScratchRoot, prefix));
}

function createSyntheticPayload(): string {
  const dir = makeTempDir("planet-msix-payload-");
  for (const name of requiredPayloadFiles) {
    writeFileSync(join(dir, name), `synthetic:${name}\n`, "utf8");
  }
  return dir;
}

test("MSIX config and manifest template declare required desktop capabilities", () => {
  const config = JSON.parse(readFileSync(msixConfigPath, "utf8"));
  expect(config.packageName).toBe(storeIdentity.packageName);
  expect(config.displayName).toBe("KinPage");
  expect(config.publisher).toBe(storeIdentity.publisher);
  expect(config.publisherDisplayName).toBe(storeIdentity.publisherDisplayName);
  expect(config.languages).toContain("zh-CN");
  expect(config.languages).toContain("en-US");

  const template = readFileSync(msixTemplatePath, "utf8");
  expect(template).toContain('Name="internetClient"');
  expect(template).toContain('Name="privateNetworkClientServer"');
  expect(template).toContain('Name="runFullTrust"');
  expect(template).toContain(`Id="${storeIdentity.applicationId}"`);
  expect(template).toContain(`Executable="${storeIdentity.executable}"`);
  const shortcut = readFileSync(join(windowsDir, "internal/desktopshortcut/shortcut_windows.go"), "utf8");
  expect(shortcut).toContain(`family + "!${storeIdentity.applicationId}"`);
});

test("build-msix.ps1 stages manifest, payload files, and generated PNG assets", () => {
  const payloadDir = createSyntheticPayload();
  const stageDir = makeTempDir("planet-msix-stage-");
  try {
    const result = Bun.spawnSync([
      "powershell",
      "-NoProfile",
      "-ExecutionPolicy",
      "Bypass",
      "-File",
      msixScript,
      "-PayloadDir",
      payloadDir,
      "-StageDir",
      stageDir,
      "-Store",
      "-AllowPrerelease",
      "-StageOnly",
      "-SkipVersionProbe",
    ]);
    if (result.exitCode !== 0) {
      throw new Error(result.stderr.toString() || result.stdout.toString());
    }

    const release = JSON.parse(readFileSync(releaseJsonPath, "utf8"));
    const expectedMsixVersion = `${release.version.split("-")[0]}.0`;
    const manifest = readFileSync(join(stageDir, "AppxManifest.xml"), "utf8");

    expect(manifest).not.toContain("{{");
    expect(manifest).toContain(`Name="${storeIdentity.packageName}"`);
    expect(manifest).toContain(`Publisher="${storeIdentity.publisher}"`);
    expect(manifest).toContain(`<PublisherDisplayName>${storeIdentity.publisherDisplayName}</PublisherDisplayName>`);
    expect(manifest).toContain(`Id="${storeIdentity.applicationId}"`);
    expect(manifest).toContain(`Executable="${storeIdentity.executable}"`);
    expect(readdirSync(stageDir)).toContain(storeIdentity.executable);
    expect(readFileSync(join(stageDir, storeIdentity.executable))).toEqual(readFileSync(join(payloadDir, "KinPage.exe")));
    expect(manifest).toContain(`Version="${expectedMsixVersion}"`);
    expect(manifest).toContain('ProcessorArchitecture="x64"');
    expect(manifest).toContain('<Resource Language="zh-CN" />');
    expect(manifest).toContain('<Resource Language="zh-TW" />');
    expect(manifest).toContain('<Resource Language="en-US" />');

    for (const fileName of requiredPayloadFiles) {
      expect(existsSync(join(stageDir, fileName))).toBe(true);
    }
    for (const assetName of expectedAssets) {
      const assetPath = join(stageDir, "Assets", assetName);
      expect(existsSync(assetPath)).toBe(true);
      const bytes = readFileSync(assetPath);
      // Verify PNG signature (89 50 4E 47)
      expect(bytes[0]).toBe(0x89);
      expect(bytes[1]).toBe(0x50);
      expect(bytes[2]).toBe(0x4e);
      expect(bytes[3]).toBe(0x47);
    }
  } finally {
    rmSync(payloadDir, { recursive: true, force: true });
    rmSync(stageDir, { recursive: true, force: true });
  }
});

test("build-msix.ps1 -Store rejects placeholder publisher and non-zero revision", () => {
  const payloadDir = createSyntheticPayload();
  const stageDir = makeTempDir("planet-msix-store-");
  try {
    const placeholderResult = Bun.spawnSync([
      "powershell",
      "-NoProfile",
      "-ExecutionPolicy",
      "Bypass",
      "-File",
      msixScript,
      "-PayloadDir",
      payloadDir,
      "-StageDir",
      stageDir,
      "-Publisher",
      "CN=KinPageLocalDev",
      "-Store",
      "-AllowPrerelease",
      "-StageOnly",
      "-SkipVersionProbe",
    ]);
    expect(placeholderResult.exitCode).not.toBe(0);
    expect(placeholderResult.stderr.toString()).toContain("Partner Center Publisher ID");

    for (const [flag, value] of [
      ["-PackageName", "org.eachroot.kinpage"],
      ["-PackageName", "puremixai.Kinpage"],
      ["-Publisher", "CN=12345678-1234-1234-1234-1234567890AB"],
      ["-PublisherDisplayName", "EachRoot"],
    ] as const) {
      const changed = Bun.spawnSync([
        "powershell", "-NoProfile", "-File", msixScript, "-PayloadDir", payloadDir,
        "-StageDir", stageDir, flag, value, "-Store", "-AllowPrerelease", "-StageOnly", "-SkipVersionProbe",
      ]);
      expect(changed.exitCode).not.toBe(0);
      expect(changed.stderr.toString()).toContain("Store identity mismatch");
      expect(existsSync(join(stageDir, "AppxManifest.xml"))).toBe(false);
    }

    const badRevisionResult = Bun.spawnSync([
      "powershell",
      "-NoProfile",
      "-ExecutionPolicy",
      "Bypass",
      "-File",
      msixScript,
      "-PayloadDir",
      payloadDir,
      "-StageDir",
      stageDir,
      "-MsixVersion",
      "0.0.1.1",
      "-Store",
      "-AllowPrerelease",
      "-StageOnly",
      "-SkipVersionProbe",
    ]);
    expect(badRevisionResult.exitCode).not.toBe(0);
    expect(badRevisionResult.stderr.toString()).toContain("requires it to be 0");
  } finally {
    rmSync(payloadDir, { recursive: true, force: true });
    rmSync(stageDir, { recursive: true, force: true });
  }
});
