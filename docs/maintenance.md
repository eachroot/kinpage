# 项目维护标准

## 当前执行方式

维护者已授权恢复 Windows CI。`Windows checks` 在面向 `main` 的 PR 和 `main` 推送时始终运行 `Windows quality checks`：仅修改[文档白名单](git-workflow.md#纯文档检查)时执行 `bun run check:docs`，其他改动执行 `bun run check` 与 `bun run security:check`。手动触发或无法可靠判断范围时执行完整检查。工作流使用只读权限和固定 Action SHA，同一分支的新提交取消旧任务，单个任务超时为 30 分钟。`Windows quality checks` 保持为 `main` 的必需检查，在任务内部进行分流，不通过工作流路径过滤跳过检查，避免 PR 永久等待。

仓库级 Actions 与 Windows 工作流均开启。Dependabot 对 GitHub Actions、Go modules 和 Bun 每周检查版本，各生态最多保留 3 个版本更新 PR；安全更新自动 PR 对受支持的依赖启用，采用独立于版本更新的数量限制。自动 rebase 保持禁用，不配置自动合并；所有依赖升级仍需本地验证、云端检查和人工合并。

Dependabot 使用标准 GitHub 托管 runner 时不消耗套餐内的 Actions 分钟数，参见 [GitHub 官方说明](https://docs.github.com/en/code-security/concepts/supply-chain-security/dependabot-on-actions)。历史上合并基础配置时曾意外启动 6 个依赖更新任务，随后暂停；现按维护者新指令恢复，保留该历史记录。

维护入口是 [Git 协作指南](git-workflow.md)、[本地发布流程](releasing.md) 和 [验收模板](release-acceptance-template.md)。维护人通过 [CODEOWNERS](../.github/CODEOWNERS) 路由；尚无第二名维护者时不要求无法完成的独立批准。

## GitHub 服务端状态（2026-11-05 核验）

| 项目 | 状态 |
| --- | --- |
| 默认分支规则 | 已启用 PR、解决审查讨论、禁止删除及非快进推送 |
| 版本标签规则 | `v*` 标签禁止更新与删除 |
| 管理员应急通道 | 保留 bypass；仅用于有记录的应急处理 |
| 必需云端状态检查 | `Windows quality checks`，只接受 GitHub Actions 的结果，要求分支与 `main` 同步 |
| 密钥扫描及推送保护 | 已启用 |
| 私密漏洞报告 | 已启用 |
| CodeQL 默认配置 | 未配置；当前 CI 执行共享质量检查与依赖安全扫描 |
| Dependabot 版本更新 | 已启用，每周检查，每生态最多 3 个未关闭 PR |
| Dependabot 安全更新 | 已启用，对受支持的依赖自动提出修复 PR |
| 依赖 PR 自动合并 | 未启用，合并前完成本地验证 |

规则配置分别保存在 [main.json](../.github/rulesets/main.json) 和 [releases.json](../.github/rulesets/releases.json)，便于审查与恢复。它们是配置记录，修改文件本身不修改远端。管理员有应急绕过能力，因此标签不可变仍是维护承诺，不是对管理员的绝对限制。

## 每次改动与依赖维护

- 开发中[按改动影响选择测试](#按改动影响选择测试)。提交前在 `windows/` 运行 `bun run check`，仅当全部改动符合[文档白名单](git-workflow.md#纯文档检查)时改用 `bun run check:docs`。
- 涉及依赖或准备发布时运行 `bun run security:check`。该检查需要访问 npm/Go 漏洞库；网络错误不能当作无漏洞。其扫描范围不含独立 Kubo 二进制和第三方模板资产。
- 依赖更新逐项或按必要的关联包处理，阅读上游变更和安全公告，核对锁文件变化，完成回归后提交。Dependabot 配置是更新提议入口，不配置自动合并。
- Actions 已固定到完整提交 SHA，保留只读默认权限。更新 SHA 时验证官方来源和对应版本，并由 Dependabot 提议后审查。
- 数据迁移、备份格式、安装器与签名变更属于重点审查项，更新对应恢复说明与验收证据。

## 按改动影响选择测试

**按影响范围选流程，把选中的流程测到用户能确认的结果。** 开发中先跑最相关的用例。改动涉及共享逻辑、影响范围不明或发现新的失败路径时，扩大到相关入口和相邻流程。无关的专项验收无需随每次编辑重复。

1. 从实际改动追到调用入口和共享状态。想清楚用户正在做什么、哪个操作会触发变化、失败时可能丢失什么。即使只改一行，共用的导航、存储或后台任务也可能影响多个入口。
2. 选择能暴露问题的最小测试范围。独立规则用单元测试，交互通过点击、键入或快捷键触发。验证界面操作能否正确保存时，用真实 `nativeui.App`、`Library` 和临时磁盘 `store` 完成操作，再重新打开资料库核对结果。
3. 修复缺陷时，尽可能先让回归用例在旧代码上因目标问题失败，再用同一用例验证修复。按风险补充取消、失败、重试或恢复路径。无法复现时，说明缺少的条件和已有证据。

| 改动涉及 | 重点验证 |
| --- | --- |
| 局部样式、文案 | 检查受影响视图的显示、截断和点击区域。若改了共用控件，抽查不同布局下的调用方。 |
| 表单、设置 | 从输入到校验和保存，检查当前页面的提示与重开后的值。涉及后台刷新时再检查焦点、光标和撤销。 |
| 草稿、导航、文章移动或删除 | 带着未保存修改从受影响入口操作。取消或失败后能继续编辑，成功后重新读取草稿，验证附件仍可用、草稿仍能发布。 |
| 公开文章与评论 | 从发布队列生成的首页跟随文章链接，覆盖自定义路径并检查评论资源。涉及浏览器渲染时再验证实际页面。 |
| 发布队列与外部服务 | 用本地服务模拟失败，保留实际请求和错误处理逻辑。检查重试何时停止、回执是否保留、后续任务能否继续。 |
| MyGo、窗口或 WebView2 | 按受影响的机制选择代表流程。涉及系统窗口、二次启动或 WebView2 生命周期时，补跑对应的原生验证。 |

例如，修改文章表单校验时，在 `windows/` 运行 `go test -count=1 -run '^TestWindowFormArticleValidationHistory$' ./internal/nativeui`。修改公开文章的评论链接时，运行 `go test -count=1 -run '^TestPublishedCommentPanelReachableFromIndex$' .`。两者可独立执行，无需每次同时运行。

交付时简述选测依据、实际命令、结果和未覆盖的相关风险。区分本地模拟服务与真实线上访问、无头交互与原生窗口验证。按上述规则完成仓库检查，涉及打包或发布时另按[发布流程](releasing.md)执行构建、审计和适用验收。

## 发布前必须取得的外部证据

程序与安装器 Authenticode 签名、干净原生 Windows 的安装/升级/卸载、声明兼容的真实备份往返，以及完整第三方许可审查。Kubo 依赖的四项无根目录许可模块已按 [发行检查记录](../windows/docs/release-audit.md) 补齐限定版本的补充证据（版本变化时须重新核验）；现有构建未签名，工具检查通过不能消除这些发布阻断项。

发布后按版本与安装包摘要定位问题，保留旧版文件和迁移证据，记录故障复现与修复；数据格式升级后不承诺直接降级。问题报告先按 [安全政策](../SECURITY.md) 和隐私要求脱敏。

参考：[GitHub rulesets](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/available-rules-for-rulesets)、[Actions 安全指南](https://docs.github.com/en/actions/reference/security/secure-use)、[Go 漏洞管理](https://go.dev/doc/security/vuln/)、[Bun audit](https://bun.com/docs/pm/cli/audit)。
