import { expect, test } from "bun:test";
import { resolve } from "node:path";
import { checkInstaller, latestBeta } from "../scripts/mygo-version";

const script = resolve(import.meta.dir, "../scripts/test-installer-native.ps1");
const baseEnv = Object.fromEntries(Object.entries(process.env).filter(([name]) => !/^(GITHUB_|RUNNER_|PLANET_NATIVE_INSTALLER_SMOKE$)/i.test(name)));

test("native installer harness is valid PowerShell without executing it", () => {
  const command = "$taskTokens=$null; $taskErrors=$null; [System.Management.Automation.Language.Parser]::ParseFile($env:PLANET_SMOKE_SCRIPT,[ref]$taskTokens,[ref]$taskErrors) | Out-Null; if ($taskErrors.Count) { $taskErrors | ForEach-Object { Write-Error $_ }; exit 1 }";
  const result = Bun.spawnSync(["powershell", "-NoProfile", "-Command", command], { env: { ...baseEnv, PLANET_SMOKE_SCRIPT: script } });
  if (result.exitCode !== 0) throw new Error(result.stderr.toString());
  expect(result.exitCode).toBe(0);
});

test("native installer harness refuses local and insufficient CI markers before reading inputs", () => {
  for (const markers of [
    {},
    { GITHUB_ACTIONS: "true", RUNNER_OS: "Windows" },
    { GITHUB_ACTIONS: "true", RUNNER_OS: "Windows", RUNNER_ENVIRONMENT: "self-hosted", PLANET_NATIVE_INSTALLER_SMOKE: "1" },
    { GITHUB_ACTIONS: "true", RUNNER_OS: "Windows", RUNNER_ENVIRONMENT: "github-hosted" },
  ]) {
    const result = Bun.spawnSync(["powershell", "-NoProfile", "-File", script,
      "-Installer", "C:\\nonexistent-planet-native-smoke\\DO-NOT-EXECUTE.exe",
      "-ExpectedSHA256", "0".repeat(64), "-ExpectedVersion", "0.0.1-alpha.1",
      "-EvidenceDir", "C:\\nonexistent-planet-native-smoke\\DO-NOT-CREATE",
    ], { env: { ...baseEnv, ...markers } });
    expect(result.exitCode).not.toBe(0);
    expect(result.stderr.toString()).toContain("Refusing normal host execution");
  }
});

test("MyGo probe selects the newest common 1.0 beta in semantic order", () => {
  const go = ["v1.0.0-beta.10", "v1.0.0-beta.9", "v1.0.0-beta.11", "v1.0.0", "v1.0.0-rc.1", "v1.1.0-beta.5"];
  const cli = ["1.0.0-beta.9", "1.0.0-beta.10", "1.0.0-beta.12", "1.0.0", "1.0.0-rc.1", "1.1.0-beta.5"];
  expect(latestBeta(go, cli)).toBe("1.0.0-beta.10");
  expect(() => latestBeta(go, ["1.0.0"])).toThrow("No common");
});

test("release notice checks use the installed CLI and the reviewed NSIS template", async () => {
  const root = resolve(import.meta.dir, "..");
  const notices = await Bun.file(resolve(root, "scripts/prepare-notices.ps1")).text();
  expect(notices).toContain("bun scripts/mygo-version.ts check");
  const result = Bun.spawnSync(["bun", "scripts/mygo-version.ts", "check"], { cwd: root });
  if (result.exitCode !== 0) throw new Error(result.stderr.toString());
});

test("another beta can reuse a reviewed hook but mismatches and template changes fail", () => {
  const template = "a1eaf483de76cee1542221de35ad76a88727e238e8bbb8ebd376d03225922b2d";
  const cli = "1.0.0-beta.42", go = "v" + cli;
  checkInstaller(go, cli, cli, go, template);
  expect(() => checkInstaller(go, "^" + cli, cli, go, template)).toThrow("exact");
  expect(() => checkInstaller("v0.0.1", cli, cli, go, template)).toThrow("must match");
  expect(() => checkInstaller(go, cli, "0.0.1", go, template)).toThrow("must match");
  expect(() => checkInstaller(go, cli, cli, "v0.0.1", template)).toThrow("must match");
  expect(() => checkInstaller(go, cli, cli, go, "changed")).toThrow("Re-audit");
});
