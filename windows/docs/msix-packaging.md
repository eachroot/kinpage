# Microsoft Store MSIX 打包说明

本仓库提供面向 Microsoft Store 与本地侧载测试的 MSIX 打包配置，位于 `windows/msix/` 与 `windows/scripts/build-msix.ps1`。

KinPage 在 Microsoft Store 有既有产品。默认配置沿用 `puremixai.KinPage`、原 Publisher 和发布者显示名 `PureMixLab`。应用显示名称为 KinPage。品牌改名时保留这些商店身份字段，避免切断原用户的更新路径。

商店包内的应用 ID 为 `Kinpage`，启动文件为 `Kinpage.exe`。桌面快捷方式保留原有的 `!Kinpage` 后缀。独立安装版的 `org.eachroot.kinpage` 和 `KinPage.exe` 仅用于独立渠道。两个包里的程序内容相同，打包与审计脚本分别核对文件名及摘要。

- [windows/msix/msix.config.json](../msix/msix.config.json)：包标识、发布者、显示名称与支持语言配置。
- [windows/msix/AppxManifest.template.xml](../msix/AppxManifest.template.xml)：`AppxManifest.xml` 模板，声明 `internetClient`、`privateNetworkClientServer` 与 `runFullTrust` 权限。
- [windows/scripts/build-msix.ps1](../scripts/build-msix.ps1)：校验版本与构建产物、从 `windows/resources/icon.png` 生成商店视觉素材，并调用 Windows SDK 的 `makeappx.exe` 生成 `.msix`。

## 前置条件

1. 已安装 Windows 10/11 SDK（包含 `makeappx.exe`，脚本会自动在 `C:\Program Files (x86)\Windows Kits\10\bin\` 下查找最新 x64 版本，也可用 `-MakeAppx` 手动指定）。
2. 已在 `windows/` 下运行 `bun run build`，生成最新的 `build/windows-amd64/` 产物。

## 本地打包与测试

在 `windows/` 下执行：

```powershell
bun run build:msix
```

脚本会校验 `KinPage.exe --planet-version` 与 [windows/release.json](../release.json) 一致，自动生成全部 MSIX PNG 图标（若在 `windows/msix/Assets/` 放置同名文件则优先使用自定义素材），并在 `.mygo/msix/<构建ID>/` 下输出 `kinpage-<版本>-x64.msix` 及 SHA-256 摘要。

如需指定独立发行目录或输出路径：

```powershell
powershell -NoProfile -File scripts/build-msix.ps1 `
  -PayloadDir '.mygo/releases/<构建ID>/windows-amd64' `
  -OutputFile '.mygo/msix/kinpage-x64.msix'
```

## 提交到 Microsoft Store

1. 打开 Partner Center 中已有的 KinPage 产品。在「产品标识」核对 `Package/Identity/Name`、`Package/Identity/Publisher` 与 `Package/Properties/PublisherDisplayName`，确认新版本高于要替换的版本。
2. 在 `windows/` 目录构建并启用商店校验。

```powershell
bun run build
powershell -NoProfile -File scripts/build-msix.ps1 -Store
```

3. 在原产品的「产品发布」中选择「开始更新」，在本次提交的「程序包」上传生成的 MSIX。确认保留要继续支持的架构，核对说明和分发范围后再提交认证。参见[微软的 MSIX 应用更新指南](https://learn.microsoft.com/en-us/windows/apps/publish/publish-your-app/msix/publish-update-to-your-app-on-store)。

### 商店校验

- `-Store` 会拒绝开发占位发布者，以及与选定配置不一致的包名、发布者或发布者显示名。独立发行的衍生产品应使用自己的完整 `-ConfigPath`，保留 KinPage 默认商店配置。
- MSIX 版本号为四段纯数字且末位为 `0`（由 `windows/release.json` 自动派生为 `Major.Minor.Patch.0`）。
- 禁止直接将预发布版本打包提交商店（若仅用于商店内部测试轨道，可显式附加 `-AllowPrerelease`）。

上传到 Partner Center 后，微软审核流程会自动对 `.msix` 重新签名，无需预先购买商业代码签名证书。

## 本地侧载与 WACK 预检

默认 MSIX 与商店安装共用身份。请在隔离环境测试侧载，在开发机上并行安装时使用单独的开发配置和证书。保留已经安装的商店版及其数据。

- **本地侧载安装**：Windows 安装未过审的本地 `.msix` 需要先使用自签名证书签名（`signtool.exe sign /fd SHA256 ...`）并将证书导入本机“受信任的人”存储区；请勿将任何 `.pfx` 私钥提交到仓库。
- **WACK 预检**：提交商店前建议使用 Windows SDK 自带的 **Windows App Certification Kit (WACK)** 对 `.msix` 执行本地认证检查。

## 已知运行注意事项

- **版本号规则**：MSIX 仅支持四段 uint16 数字（`Major.Minor.Build.Revision`），不支持 SemVer 预发布后缀；`windows/release.json` 仍是唯一版本来源。
- **容器虚拟化与子进程**：MSIX 会虚拟化 `%APPDATA%` / `%LOCALAPPDATA%` 写入。打包后须在干净 Windows 10/11 环境下实际验证内置 `ipfs.exe`（Kubo）启动/退出、本地网关端口、WebView2 渲染与备份导入导出。
