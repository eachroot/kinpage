# KinPage 的 MyGo 1.0 beta 验证

这组实验使用 KinPage 的 `store`、订阅数据和 Lucide 图标，在精简的原生窗口中测试响应式更新。完整客户端另外编译。实验只使用临时合成资料库，发布进度由测试写入本地任务，不会启动 Kubo 或对外发布。

## 复测

在 `windows/` 目录运行以下 PowerShell 命令。

```powershell
# 使用项目锁定的 CLI 检查原生 UI 的信号读写和样式用法
bun install --frozen-lockfile
bun run mygo vet .

# 验证编辑、预览、任务、订阅及常用控件
powershell -NoProfile -File internal/nativeui/testdata/mygo1/verify.ps1

# 加测真实隐藏窗口、WebView2、完整客户端编译和原生界面回归测试
powershell -NoProfile -File internal/nativeui/testdata/mygo1/verify.ps1 -Native -CheckClient

# 指定历史版本重现问题，也可以带 v 前缀
powershell -NoProfile -File internal/nativeui/testdata/mygo1/verify.ps1 -Version 1.0.0-beta.10 -Native
```

- 默认从 Go 模块和 npm `mygo-cli` 共同发布的 1.0 beta 中按语义版本选择最新项，排除正式版和 RC。传入 `-Version` 可直接选择一个 Go 版本，不查询版本列表。自动选版和首次解析依赖需要网络。
- 每次创建独立的 `.mygo/mygo1-<随机编号>/` 目录，输出选定版本、备用 `beta.mod` 和 `beta.sum`。`-Native` 需要 Windows 桌面和 WebView2，保存 `loading.png`、`plain.png`、`signal.png`。
- `-CheckClient` 直接编译当前客户端，生成 `client.exe`，并用同一版本运行 `./internal/nativeui` 测试。它使用独立的模块文件，不改动项目源码、锁文件或已安装的 CLI。请与 `bun run build` 分开运行，打包期间 MyGo 会创建和移除临时的 Windows 资源文件。
- 脚本会报告请求检查的失败项并返回非零退出码。单独运行交互验证通过，仍须检查整个客户端的编译、测试与打包。

## 迁移前的基线（2026-12-22）

基线为 `837c9e4`，Go 1.27.5、Bun 1.3.5、Windows amd64。自动选中 `v1.0.0-beta.14`。另在隔离的 Git 副本同步升级 Go 模块和 npm CLI，冻结安装后核对二进制版本，并对副本实际应用迁移器。两种方法得到相同的客户端编译诊断数量。

| 范围 | 实测结果 |
|---|---|
| 直接替换依赖 | 编译失败，45 个生产文件共 4,243 条带文件位置的诊断。 |
| 自动迁移 | 工具改写 49 个文件并留下 1,487 条提示。生产代码还有 396 条编译诊断，涉及 45 个文件。诊断可能互相引发，不能直接当作独立缺陷计数。 |
| 原有测试 | 32 个 Go 包通过，8 个包没有测试。`windows` 与 `windows/internal/nativeui` 编译失败。单独编译原有 UI 测试又发现 10 个测试文件有 54 条诊断。 |
| 精简窗口 | `Window.Invalidate()` 后画面与加载页逐字节一致。通过 `Window.Update` 修改信号后，窗口切换到编辑与预览界面。两次创建、加载本地 HTML 和销毁不受信任的 WebView2 实例均通过。 |
| 交互 | 五组测试重复 10 轮通过。覆盖任务状态与订阅回调、取消迟到的结果、模拟中文输入与撤销重做、草稿保存重开、深色与缩放、通知过期、代码折叠复制、列表搜索清空、选中和焦点、弹层关闭。 |
| 工具与发布 | beta 副本的 107 项 Bun 测试通过，许可通知可生成。完整 `bun run check` 停在 Go 静态检查，`bun run build` 在生成绑定所需的 Go 编译阶段失败。没有生成 beta 客户端或安装包。 |
| 安全检查 | Bun 审计及验证程序单独的 Go 扫描通过。完整 beta 项目因包加载失败未通过 `govulncheck`。 |

指定 `beta.10` 时，原生窗口和 WebView2 均通过。模拟中文输入后撤销，缓冲区变空，预览及字数仍显示旧值，额外推进一秒也未恢复。实验中显式调用 `editor.State.Refresh()` 可以刷新画面。`beta.14` 无需这一步，通过同一断言。

## 迁移后的验证

客户端的 Go 模块和 CLI 已同步到 `v1.0.0-beta.14`。窗口通过 `Window.Update` 派发后台更新，文本输入、预览、列表和分栏使用信号。直接编译客户端和原生界面测试时，上述 396 条生产代码诊断及 54 条测试诊断均已消除。

回归测试覆盖异步加载、列表搜索和清空、后台刷新时的输入焦点与光标位置、模拟中文组合输入、撤销重做、保存后继续输入、阅读目录定位。真实 Windows 输入法、在线发布和安装升级仍需单独验收。

运行 `verify.ps1 -Native` 时还会执行 `go test -tags kinpage_native -count=1 -timeout 1m -run '^TestDesktopNativeWindow$' .`（工作目录为 `windows/`）。测试在临时目录和独立进程中挂载客户端的 `nativeui.App`、`Library` 和磁盘资料库，验证草稿保存、二次启动通知和两次打开与释放 WebView2。预览内容使用本地 HTML。托盘图标点击、系统文件选择框及输入法仍需手动验收。

单独验证备份往返时，可把 `PLANET_TEST_KUBO` 设为本地构建的 `ipfs.exe` 完整路径，在 `windows/` 运行 `go test -count=1 -run '^TestDesktopPlanetBackupRoundTrip$' .`。测试在两个空的临时资料库间离线导入导出，使用测试时生成的站点和密钥。
