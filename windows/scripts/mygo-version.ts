import { readFileSync } from "node:fs";
import { createHash } from "node:crypto";
import { join, resolve } from "node:path";

const root = resolve(import.meta.dir, "..");
const moduleName = "github.com/egoist/mygo";
const beta = /^1\.0\.(?:0|[1-9]\d*)-beta(?:\.(?:0|[1-9]\d*))?$/;

function run(...cmd: string[]) {
  const result = Bun.spawnSync(cmd, { cwd: root, stdout: "pipe", stderr: "inherit" });
  if (result.exitCode !== 0) throw new Error(cmd[0] + " " + cmd[1] + " failed");
  return result.stdout.toString().trim();
}

export function latestBeta(goVersions: string[], cliVersions: string[]) {
  const available = new Set(cliVersions);
  const versions = goVersions.map(v => v.replace(/^v/, ""))
    .filter(v => beta.test(v) && available.has(v));
  const version = versions.sort(Bun.semver.order).at(-1);
  if (!version) throw new Error("No common MyGo 1.0 beta found in Go and npm");
  return version;
}

function resolveBeta(requested?: string) {
  if (requested) {
    const version = requested.replace(/^v/, "");
    if (!beta.test(version)) throw new Error("Specify a MyGo 1.0 beta version");
    return version;
  }
  return latestBeta(
    run("go", "list", "-m", "-versions", moduleName).split(/\s+/),
    JSON.parse(run("bun", "pm", "view", "mygo-cli", "versions", "--json")),
  );
}

// Review the code that emits the uninstall hook when it changes, independently
// of the release number. See docs/release-audit.md.
const reviewedTemplates = new Set([
  "6bb70b993168cc7b8bdeabbb178a9aef0ef053dcda589f36045920eb5d669a87",
  "a1eaf483de76cee1542221de35ad76a88727e238e8bbb8ebd376d03225922b2d",
  "3e79a57e25886cb18db5f2566b9cd527dce2dbcc1b504fda6267bea84902b7a9",
]);

export function checkInstaller(moduleVersion: string, declared: string, installed: string,
                               binary: string, template: string) {
  if (!/^\d+\.\d+\.\d+$/.test(declared) && !beta.test(declared)) {
    throw new Error("Expected an exact stable or 1.0 beta mygo-cli version");
  }
  if (moduleVersion !== "v" + declared || installed !== declared || binary !== moduleVersion) {
    throw new Error("MyGo module, declared CLI, installed CLI and binary versions must match");
  }
  if (!reviewedTemplates.has(template)) {
    throw new Error("MyGo NSIS template changed. Re-audit the installer hook before building.");
  }
}

async function checkInstalled() {
  const mod = JSON.parse(run("go", "list", "-m", "-json", moduleName));
  if (mod.Replace || !mod.Dir) throw new Error("Expected an unmodified MyGo module");
  const read = (file: string) => JSON.parse(readFileSync(join(root, file), "utf8"));
  const declared = read("package.json").devDependencies["mygo-cli"];
  const installed = read("node_modules/mygo-cli/package.json").version;
  const { binaryPath } = await import("mygo-cli");
  const info = run("go", "version", "-m", binaryPath());
  const binary = info.match(/^\s*mod\s+github\.com\/egoist\/mygo\s+(\S+)/m)?.[1];
  if (!binary || !/^\s*path\s+github\.com\/egoist\/mygo\/cmd\/mygo\s*$/m.test(info) ||
      !/^\s*build\s+vcs\.modified=false\s*$/m.test(info)) {
    throw new Error("Cannot verify the MyGo CLI build metadata");
  }
  const template = readFileSync(join(mod.Dir, "cmd/mygo/nsis.go"));
  checkInstaller(mod.Version, declared, installed, binary, createHash("sha256").update(template).digest("hex"));
}

if (import.meta.main) {
  switch (Bun.argv[2]) {
    case "beta": console.log("v" + resolveBeta(Bun.argv[3])); break;
    case "check": await checkInstalled(); break;
    default: throw new Error("Usage: bun scripts/mygo-version.ts beta [version] | check");
  }
}
