# 手机协同发布

**KinLink（邻通）** 连接 KinPage Mobile（邻页移动端）和 KinPage 桌面端。使用中继配对时，[KinLink 设备中继](https://github.com/eachroot/kinlink) 负责在设备间转发请求和回执。桌面端的功能入口叫「手机远程」。

在 Windows 邻页的「设置 → 更多设置 → 插件」启用「手机远程」，点该插件的设置按钮，连接中继并生成配对二维码。在手机版打开「设置 → 桌面连接 → 与电脑配对」，扫码并授权这台手机。也可以粘贴桌面上复制的配对链接。配对后，你可以在手机上查看各台电脑是否在线，选择要连接的电脑。也可以在电脑上单独撤销某部手机的权限。

KinLink 默认关闭，填写中继地址不会自动启用插件。停用插件会断开中继并让当前配对码失效。中继地址和已经授权的手机会保留，重新启用后可用原配对连接。已经受理的任务继续由桌面处理，连接恢复后可按原任务 ID 查询。

从 Windows 的编辑器、快速发布或「发布站点」发起的任务，与手机发起的任务使用桌面资料库中的同一队列。点击工具栏的「发布任务」查看来源、阶段、任务 ID 和发布结果。退出并重新打开邻页后，队列继续处理未完成的任务。手机在任务页恢复连接后继续查进度。

首次使用共享任务时，邻页会在你打开工作区或创建任务时，将资料库保存为第 5 版格式。桌面身份、文章和受理记录随资料库保存。首次写入第 5 版前，已有资料库的原始文件会备份为 `library-before-v5-*.json`。打开第 5 版资料库需要支持共享任务的 Windows 构建。

## 运行中继

**KinLink 官方中继**　新配对默认使用 `https://kinlink.eachroot.com` 和 `wss://kinlink.eachroot.com/remote/v1/connect`。[KinLink 官网](https://kinlink.eachroot.org/zh/) 提供[配对指南](https://kinlink.eachroot.org/zh/#guide)和交稿步骤。如使用已停用的官方中继，请先核对待交稿件和已受理的任务，再在桌面选择 `https://kinlink.eachroot.com`，用手机扫描新二维码重新配对。自建中继地址由使用者选择。

更换中继前先核对待交稿件和已受理的任务。桌面使用[中继源地址计算连接身份](../internal/remoteworkspace/host.go)，并[按中继地址验证设备授权](../internal/remoteworkspace/devices.go)。切换后要从桌面重新生成配对码，手机扫码连接。自建中继无需跟随官方换域。

手机和桌面使用 `/remote/v1` 接口。[KinLink 设备中继](https://github.com/eachroot/kinlink) 提供中继源码、Docker Compose 和 Nginx 站点配置。配对二维码包含 `kinlink://pair` 链接。手机提交任务时用 `X-KinLink-Desktop-Id` 指明桌面，中继和桌面按同一协议转发和核验。

迁移期间，先升级中继和手机端，再用新版桌面生成配对码。新版 Android 扫码或粘贴时仍接受旧的 `kinpage://pair`，系统深链只注册新方案。一次任务请求同时携带相同值的 `X-KinLink-Desktop-Id` 和 `X-Kinpage-Desktop-Id`。转发时保留这两个字段，避免重复添加。新中继与桌面拒绝冲突值或重复字段。

使用自托管中继时，在桌面设置中填写自己的 HTTPS 地址，再点击「连接中继」。发布方可在构建桌面程序时通过 Go 链接参数 `-X=main.remoteRelayOrigin=https://relay.example.org` 更改预填地址。Windows 主动建立 WSS 连接，家庭路由器无需开放入站端口。手机扫码后会获取同一个 HTTPS 地址，发布后的公开文章由站点的托管服务提供。

配对码由桌面端生成，五分钟内有效，只能使用一次。手机在收到回执前保留为这次配对生成的凭据，因此回执丢失后可以安全重试。桌面端会把用于验证设备的摘要保存在本机，并使用 Windows DPAPI 保护桌面连接中继的安装密钥。中继终止 TLS 并转发数据，运营者及 HTTPS 入口必须可信。中继不保存授权、文章或任务。手机使用 `POST /remote/v1/desktops/{hostId}/pair` 配对，后续访问 `/remote/v1/desktops/{hostId}/mobile/` 下面的工作区、文章列表与发布任务。桌面离线时中继返回 `503`。

## 手动连接

如果已配置可直连的 HTTPS 入口，仍可在手机上选择「手动连接」。在 Windows 的插件设置中启用「本地 API」，再打开该插件设置启用 Basic 认证。默认监听 `127.0.0.1:8086`。可信 HTTPS 入口转发 `/v0/mobile/*`，保留 `Authorization`、`X-KinLink-Desktop-Id` 与 `Idempotency-Key` 请求头。

本地 API 和手机远程分别启停。停用本地 API 会关闭本地监听，端口和认证保留。通过中继配对的手机仍可连接，已进入共享发布队列的任务继续运行。

## 移动接口

- `GET /v0/mobile/workspace` 返回稳定的桌面 ID、任务协议版本和站点发布能力。`articlesVersion: 1` 表示桌面支持读取文章与草稿列表。
- `GET /v0/mobile/articles` 使用与任务查询相同的鉴权和 `X-KinLink-Desktop-Id` 校验。通过中继访问时使用 `GET /remote/v1/desktops/{hostId}/mobile/articles`。中继也需支持这条路由，旧版中继会返回 `404`。
- `POST /v0/mobile/publish-tasks` 持久化文章和任务后返回 `202`。相同操作键和相同内容重试时，返回原任务及当前进度。
- `GET /v0/mobile/publish-tasks` 和 `GET /v0/mobile/publish-tasks/{taskId}` 查询任务记录。任务请求校验所选桌面 ID。
- 旧版移动端专用的站点列表和同步发文接口也接入共享队列。新版按任务 ID 查询发布进度。

### 写作台每日内容

通过 KinLink 配对或手动直连获取 `GET /v0/mobile/workspace` 时，响应中的 `daily` 与桌面写作台共用[每日文案和日历](writing-desk-calendar.md)。旧版 `GET /v0/mobile/sites` 仍只返回站点数组。

| 字段 | 说明 |
| --- | --- |
| `date` | 桌面本地日期，格式为 `YYYY-MM-DD`。 |
| `calendarText` | 月日、星期、农历和当天节气。例如 `12月24日 · 星期四 · 农历冬月十六`。 |
| `quote` | 写作台当天显示的原句。 |
| `imageUrl` | 当天的默认插画，取自 `images`。优先使用桌面写作台选中的内置画风，兼容只读取单图的客户端。 |
| `images` | 当天 6 张插画的公开 HTTPS 地址组成的字符串数组。按[内置画风](writing-desk-calendar.md)的固定顺序排列，切换默认图不会重排数组。 |

手机点“换一版”会从当前图切到下一张，最后一张之后回到第一张。选择只在手机上生效。刷新时，若桌面身份、日期、默认图或图片列表发生变化，手机重新采用桌面的默认图。旧桌面仅提供 `imageUrl` 时显示单图，图片不可用时回退到内置插画。

每日内容在读取工作区时计算。桌面点击“换一版”后，手机下次刷新会使用相应的内置画风。跨过本地午夜后恢复新一天的默认画风。2 月 29 日沿用 2 月 28 日的文案与插画，日期和农历仍按 2 月 29 日计算。

图片由手机单独读取，不应附带桌面登录信息、设备令牌或任务请求头。工作区不会访问图片服务器，也不会发送本地图片或文件路径。

### 写作统计与徽章

通过 KinLink 或手动直连获取 `GET /v0/mobile/workspace` 时，`writingStats` 和 `badges` 与 `daily` 同级。两者来自同一份桌面资料库快照，以 `daily.date` 为当天日期。下例为一篇文章和一篇草稿的统计节选。

```json
{
  "writingStats": {
    "totalChars": 1200, "totalDrafts": 1, "publishedCount": 1,
    "activeDaysCount": 2, "currentStreak": 2, "bestStreak": 2,
    "activeDates": ["2026-12-23", "2026-12-24"]
  },
  "badges": [
    { "id": "active_days", "kind": "active_days", "value": 2, "tier": 1, "currentGoal": 1, "nextGoal": 7, "progress": 0.2857142857142857, "unlocked": true },
    { "id": "streak", "kind": "streak", "value": 2, "tier": 1, "currentGoal": 2, "nextGoal": 7, "progress": 0.2857142857142857, "unlocked": true },
    { "id": "published", "kind": "published", "value": 1, "tier": 1, "currentGoal": 1, "nextGoal": 5, "progress": 0.2, "unlocked": true },
    { "id": "planet", "kind": "planet", "value": 0, "tier": 0, "currentGoal": 0, "nextGoal": 1, "progress": 0, "unlocked": false }
  ]
}
```

- `totalChars` 累计所有有效站点的已发布文章和已保存草稿正文，按 Unicode 码点计数，跳过半角空格、制表符、回车和换行。已归档站点参与统计，回收站和待删除站点不计。修改已发布文章时，单独保存的草稿另计一份。
- `activeDates` 按桌面本地日期升序去重，包含每篇文章和草稿的创建日及最后修改日，无记录时为 `[]`。`currentStreak` 从今天向前数，今天未写时从昨天开始。连续写作徽章使用历史最长记录 `bestStreak`。
- `value` 为当前值，`tier` 为已达等级。未解锁时 `tier` 和 `currentGoal` 均为 0。`progress` 为当前值除以下一级目标 `nextGoal`，满级时 `nextGoal` 为 0，进度为 1。手机按返回顺序显示，直接使用桌面下发的等级、进度和解锁状态。

| 徽章 ID 与类型 | 统计项 | 各级门槛 |
| --- | --- | --- |
| `active_days` | 累计写作天数 | 1、7、30、100、365 |
| `streak` | 连续写作记录 | 2、7、14、30、100 |
| `published` | 文章发布里程碑 | 1、5、20、50、100 |
| `planet` | 有发布记录的站点数 | 1、3、5、10 |

离线时，手机优先沿用所选桌面上次同步的快照，跨天更新日历和当前连续天数。连接旧版桌面或没有有效快照时，按相同规则统计手机可用的稿件和站点发布记录。同一稿件只计一次。只有摘要时无法精确还原正文字数，旧草稿缺少创建时间时使用升级前的最后修改时间。

### 文章与草稿同步

手机刷新工作区后读取所有可见站点的已发布文章和已保存草稿，按 `updatedAt` 倒序排列。已归档站点仍可读取。移入回收站的文章、已删除的草稿和已移除站点的所有内容均不返回。成功响应会替换该桌面在手机上的整份列表，空列表为 `{"articles":[]}`。请求失败时应保留上次同步的列表。

每项包含 `articleId`、`siteId`、`siteName`、`title`、`preview`、`status` 和 `updatedAt`。状态为 `published` 的文章带有发布日期 `publishedAt`，有公开地址时还会提供 HTTPS 链接 `articleUrl`。时间使用 Unix 毫秒。状态为 `draft` 的草稿使用自己的 ID，即使正在修改已发布文章也不会覆盖原文。已授权设备可读取草稿标题和预览，接口不返回全文或附件字段。

预览提取 Markdown 正文的可见文字，合并空白，最多 180 个字符。当前 Android 客户端单次读取上限为 256 KiB，桌面会按需缩短预览，保留所有记录。若仅元数据就超过上限，当前 Android 客户端无法完成这次同步。

### 发布任务和图片

任务记录了此次发布的站点 CID。如果站点已配置 KinPin，桌面端读取远端快照时会将快照的 CID 与本次发布的 CID 比对，匹配后提供核验时间和 HTTPS 文章链接。核验超时会在原任务中显示失败原因。

如果保存的是已停用的官方地址，或服务返回 HTTP 410，任务会立即报告 `kinpin_endpoint_gone` 并保留 IPNS 发布回执。打开桌面端「站点设置 → 发布与固定 → 服务」，编辑 KinPin。官方服务使用 `https://kinpin.eachroot.com`，自建服务请核对自己的地址。更换地址后需重新输入本站令牌。保存后点击「触发同步」，再用「查询状态」核对 CID。站点内容未变时无需重新发布。

工作区返回 `publishImagesVersion: 1` 时支持随稿提交一张 JPEG。带图请求以 `{"markdown":"正文","jpeg":"Base64 图片"}` 作为 `content`，图片上限为 512 KiB。桌面把图片与文章放进同一个站点快照，并在发布前核对图片摘要。首次持久化带图任务时资料库升级到第 6 版，原始数据保留在 `library-before-v6-*.json`。

## 联调

在 Windows 上使用本地编译的 KinLink 中继和桌面服务即可验证设备协同。测试在回环地址启动临时中继，用模拟手机请求验证协议，数据写入临时资料库。假设两个仓库位于同一父目录，进入 KinPage 的 `windows/` 目录后执行以下命令。

```powershell
$relay = Join-Path $env:TEMP ("kinlink-" + [guid]::NewGuid() + ".exe")
$relayDir = if (Test-Path ..\..\kinlink\go.mod) { "..\..\kinlink" } else { "..\..\kin-remote" }
go -C $relayDir build -o $relay ./cmd/kin-remote
if ($LASTEXITCODE) { throw '中继编译失败' }
$previous = $env:KINPAGE_RELAY_BINARY
try {
    $env:KINPAGE_RELAY_BINARY = $relay
    go test ./internal/remoteworkspace -run '^TestPairedMobileClientRecoversSharedPublication$' -count=1 -v
    if ($LASTEXITCODE) { throw 'KinLink 联调失败' }
} finally {
    $env:KINPAGE_RELAY_BINARY = $previous
    Remove-Item -LiteralPath $relay
}
```

联调覆盖配对、目标桌面校验、回执丢失后的重试、桌面离线和重启、带图交稿、任务查询、文章与关联草稿同步、站点移除和撤销授权。重复交稿应只产生一篇文章和一条任务。发布完成状态由测试模拟。Android 应用的扫码与本地数据处理需在移动端另行验证。

在已完成 Android 依赖缓存的机器上，还可以用真实 Kotlin 客户端直连临时 HTTPS 服务。此测试覆盖回执丢失、桌面重启、幂等重试和两种来源的任务列表，使用独立的测试证书和临时资料库。它不启动手机界面，也不对外发布。

```powershell
$previous = $env:KINPAGE_MOBILE_CLIENT_DIR
try {
    $env:KINPAGE_MOBILE_CLIENT_DIR = (Resolve-Path ..\..\kinpage-mobile).Path
    go test -count=1 -timeout 5m -run '^TestMobileClientSharedPublishIntegration$' -v .
    if ($LASTEXITCODE) { throw 'Android 客户端联调失败' }
} finally {
    $env:KINPAGE_MOBILE_CLIENT_DIR = $previous
}
```
