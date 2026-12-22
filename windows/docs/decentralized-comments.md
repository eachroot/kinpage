# KinPage for Windows 去中心化评论方案

[KinTalk（邻语）](https://github.com/eachroot/kintalk) 提供评论服务，[KinTalk-kit](https://github.com/eachroot/kintalk-kit) 是可独立嵌入静态网站的网页组件。KinPage 的「Nostr 评论」插件随站点发布组件副本，默认连接 KinTalk。站主也可以选择兼容的其他中继。

**状态**　内置插件试点已接入 Windows 和公开文章页。下文同时记录首版实施范围与后续节点部署方案。

首版面向使用 KinPage 内置模板发布的 HTTPS 文章页。读者在文章页用 Nostr 身份留言或回复，即使站主的电脑离线，中继也能接收留言和回复。站长在 Windows 同步和审核，批准公开归档的评论随站点发布。站长可以配置自己的中继，并保留可在其他节点验证的原始签名事件。 [原始讨论](https://share.google/aimode/b3r6lSXhfICtA8jat)

```mermaid
flowchart LR
    Reader["读者浏览器"] -->|"签名、投递和订阅"| Relay["Nostr 评论中继 A / B"]
    Relay -->|"同步原始签名事件"| Windows["KinPage for Windows"]
    Windows -->|"审核后生成站点快照"| Pin["IPFS / KinPin"]
    Pin -->|"文章与历史评论"| Reader
```

KinPin 按站点的 IPNS 或 ENS 来源固定和核验网站快照。`ethna-gateway` 提供公开访问入口。KinLink 的 `/remote/v1` 负责将已配对手机的请求转给在线桌面。新增的评论中继负责持久化评论事件和实时订阅。 [KinPin](https://github.com/eachroot/kinpin) · [ethna-gateway](https://github.com/eachroot/ethna-gateway) · [Windows 手机协同发布](mobile-publish-tasks.md#运行中继)

## 内置插件首版

| 位置 | 接入方式 |
| --- | --- |
| Windows 插件清单 | 「Nostr 评论」默认关闭。在全局插件列表启用后，到「站点设置 → Nostr 评论」选择是否向该站点的读者开放评论。停用保留各站点的配置、已同步事件和审核记录。 |
| 站点发布 | 主发布流程和手动部署在发送站点前执行同一个 Go 扩展。在 KinPage 内置模板的文章页插入评论区、公开配置、已批准归档和一个本地脚本。 |
| 读者浏览器 | 在已发布的 HTTPS 文章页查看评论、留言和回复。首次留言时，新版脚本默认会为读者创建本站访客身份。读者也可以选择 NIP-07 签名器。网页通过 WSS 直接读写中继。关闭桌面应用后，中继照常接收并提供评论。 |
| 评论中继 | 未配置时默认使用 `wss://kintalk.eachroot.com/`。站长可改为兼容的自建中继。再次启用站点评论会保留已保存的自定义中继和固定标识。 |

当前发布队列会把同一份暂存目录交给所有自动发布目标，Pages 和 SSH 的手动部署则另行暂存。评论扩展要覆盖两个入口，并在 CID 计算和任何目标上传前完成。生成阶段使用已保存的配置和已有归档。中继离线时，网站仍可发布并显示已有归档。 [主发布入口](../library_publish.go) · [手动部署](../deployment.go) · [发布前扩展设计](plugin-system.md#发布前中后的分工)

只部署到 Pages 或 SSH 的站点可以在首次开启时登记一个稳定的 HTTPS 根地址。评论标识通过该地址和文章 UUID 生成。首次发布后沿用同一个根地址，换域名、网关和发布目标仍查询原讨论串。

在站点设置关闭评论后，下一次发布会从该站点的新快照移除评论区。全局停用后，新发布的站点快照也不再生成评论区。已经发布的页面继续按各自快照中的配置工作。要恢复原有讨论串，请重新启用评论，沿用原来的讨论标识和中继，再发布一次站点。

首版验收至少有一个真实公开 HTTPS 入口可在文章页内直接发送顶层留言和回复。用另一浏览器会话重新打开文章，验证回复仍归属于正确的父评论。验收要记录实际使用的模板、页面入口、签名器和测试中继。

首版原生收件箱可手动同步一个中继，批准归档、隐藏评论或恢复为待审核。读者实时看到通过验签的事件，归档及隐藏规则在重新发布后生效。自动回补、多节点、NIP-09 撤回和归档备份迁移在后续实现。

### 站点本地脚本与普通静态网站

按 [EachRoot 域名规划](../../docs/kinpage-ecosystem.md#域名分配)，[KinTalk 官网](https://kintalk.eachroot.org/zh/) 提供[接入指南](https://kintalk.eachroot.org/zh/#guide)和[在线演示](https://kintalk.eachroot.org/zh/#demo)。托管脚本地址为 `https://cdn.eachroot.com/kintalk/v1/comments.js`。浏览器通过 `wss://kintalk.eachroot.com/` 收发评论，客户端可通过 HTTPS 读取 NIP-11 中继信息。变更指南或脚本地址时，文章的讨论标识保持不变。

以下示例使用现有地址。KinPage 的发布流程和已生成的站点均无需访问官方 CDN。

独立项目 [KinTalk-kit](https://github.com/eachroot/kintalk-kit) 提供浏览器组件。KinPage 内置一份单文件版本，发布时将它和依赖许可证复制到站点的 `kinpage-plugins/kintalk/`。发布器在文章正文之后保留预渲染评论区和 `data-comment-config`，在 `</body>` 前添加以下引用。

```html
<script src="../kinpage-plugins/kintalk/comments.js" defer></script>
```

脚本包含样式和验签逻辑，读取该页的固定 `topic`、中继、已批准事件和隐藏列表。发布和浏览文章均无需从外部脚本服务器下载组件。实时留言与回复仍需连接中继。没有 JavaScript 时，读者也能阅读快照里已批准的历史评论。

普通静态网站可参考[KinTalk 接入示例](https://kintalk.eachroot.org/zh/#guide)，将以下脚本放到文章模板中希望显示评论的位置。

```html
<script src="https://cdn.eachroot.com/kintalk/v1/comments.js" defer></script>
```

启用 KinPage 插件的站点无需再插入上述远程脚本。旧版 `pin.ethna.me/comments.js` 和 `comments.ethna.me/v1/comments.js` 均已停用。生成网页时，KinPage 会从 Head、Body 开头和 Body 结尾的自定义代码副本中跳过直接引用该地址的脚本标签，保留其他片段和本地保存的原文。此规则覆盖首页、文章和其他生成页面，关闭 Nostr 评论也不会恢复旧脚本。重新发布后才会更新在线页面。已发布的旧快照仍保留原引用。

站点设置检测到旧脚本时会提示。旧 KinPin 留言不会自动迁移到 Nostr。导入站点沿用原有的自定义代码限制，导入备份不会被改写。

### 试点验收记录

- 使用内置 **Notebook** 模板生成合成文章并部署到临时 Cloudflare Worker。独立的 SQLite Durable Object 中继验证并保存原始签名事件。
- Windows 上确认没有 KinPage 进程。两个隔离浏览器会话通过符合 NIP-07 接口的测试签名器分别发送顶层评论和回复，中继均返回接收成功。新会话从公开文章和另一访问路径回读同一讨论串。
- Windows 端用同一同步代码从中继查询并验签这两个事件，然后发布含归档的新版网站。部署更新后，中继仍返回原事件 ID，浏览器禁用 JavaScript 后也能直接读到静态归档中的评论和回复。仓库测试验证停用后重新构建时移除评论区，并保持发布缓存完整。

复现试点快照时，从 `windows/` 使用 [试点快照测试](../library_nostr_comments_test.go) `TestNostrTrialSnapshot`。设置 `KINPAGE_NOSTR_TRIAL_ORIGIN` 为测试 HTTPS 站点地址，设置 `KINPAGE_NOSTR_TRIAL_OUTPUT` 为新输出目录。独立中继另设 `KINPAGE_NOSTR_TRIAL_RELAY` 为实际 WSS 地址，留空时沿用同域 `/relay` 试点。重新生成同一篇文章时传入首次输出的文章 ID 至 `KINPAGE_NOSTR_TRIAL_ARTICLE`。设置 `KINPAGE_NOSTR_TRIAL_ARCHIVE=1` 可从该中继回读并归档已提交事件。仅对合成测试文章使用此自动批准模式。

## 评论如何关联到文章

启用评论时，将固定的规范 HTTPS 根地址与文章 UUID 组成评论标识。IPNS 站点默认使用含站点 IPNS 名称的地址。资料库保存根地址，发布页面保存完整标识。生成器统一 UUID 大小写和尾斜杠，去掉查询参数和片段。文章改标题、改 slug、换访问网关或发布新 CID 后，页面仍写入同一个标识。恢复原站点时从备份恢复这份关联。现有渲染器已经按文章 ID 生成文章目录，可在这一层写入评论标识。 [文章渲染](../internal/sitegen/template.go) · [NIP-73](https://github.com/nostr-protocol/nips/blob/master/73.md)

评论统一使用 NIP-22 的 `kind:1111`，内容使用纯文本。大写标签指向根文章，小写标签指向直接回复的对象。 [NIP-22](https://github.com/nostr-protocol/nips/blob/master/22.md)

| 事件 | 根标签 | 父标签 |
| --- | --- | --- |
| 直接评论文章 | `I` 为文章规范地址，`K` 为 `web` | `i` 为同一个规范地址，`k` 为 `web` |
| 回复某条评论 | 保留原来的 `I` 和 `K` | `e` 指向父评论事件 ID，`k` 为 `1111`，`p` 为父评论作者公钥 |

网页和 Windows 使用相同的 `kinds` 与大写 `#I` 过滤器。下例的网关名称和 `SITE_IPNS` 均为占位值。中继通过 `EOSE` 标记本轮历史事件返回结束，后续仍可推送符合条件的新事件。 [NIP-01](https://github.com/nostr-protocol/nips/blob/master/01.md)

```json
[
  "REQ",
  "article-comments",
  {
    "kinds": [1111],
    "#I": ["https://gateway.example.net/ipns/SITE_IPNS/30ee7516-4a16-4e7c-bb21-8bdf9c8cff01/"]
  }
]
```

## Windows 和文章网页

### 设置与公开网页

- 站长在站点设置开启评论，确认中继地址和固定评论标识根地址，再保存并发布。更换中继时需单独迁移历史评论。只更改中继地址不会复制原有数据。
- 网页直接展示站点快照里已归档的历史评论，同时订阅中继。合并前校验事件 ID、签名、根文章和父评论关系，以事件 ID 去重。只按纯文本渲染留言。即使所有中继都离线，只要读者能打开站点快照，就仍能看到文章和已归档的评论。
- 访客密钥由浏览器生成，使用不可导出的 AES-GCM 密钥加密后保存在同源 IndexedDB 中。同源脚本仍可访问该存储，不能将访客身份当作独立钱包。清除站点数据后身份丢失。存储不可用时保留草稿，读者可明确选择本页临时身份后重新发送。选择 NIP-07 时由外部签名器保管私钥。前端将同一个签名事件投递到配置的节点，收到 `OK` 后更新对应节点的送达状态。回执超时后重试原事件，保留相同事件 ID。 [NIP-07](https://github.com/nostr-protocol/nips/blob/master/07.md) · [NIP-01](https://github.com/nostr-protocol/nips/blob/master/01.md)

`ethna-gateway` 的 `/ipns/` 路径入口对页面启用沙箱，文档处于不透明源。联调时分别验证脚本和归档资源加载、WebSocket 连接以及签名器能否注入。Windows 生成的静态评论区可以直接阅读。签名不可用的入口提供普通 HTTPS 文章链接，沿用原文章的评论标识。 [网关路径代理](https://github.com/eachroot/ethna-gateway/blob/main/ipns-route.mjs)

### 同步、审核和备份

- 新增站长收件箱，支持按篇同步、批准归档、隐藏、恢复和导出。保存原始签名事件、每个节点的同步进度及审核状态。重连时回补一段已查询的历史并按事件 ID 合并，避免只靠最新时间戳而漏掉晚到的事件。
- 默认实时显示签名有效且通过站点显示规则的评论。只有站长批准的评论进入公开归档。隐藏规则随新版站点发布，并同时应用于归档和实时事件。审核备注等本地数据随资料库备份保存。恢复原站点后应保留评论关联和审核状态。
- 评论者撤回留言时，按 `kind:5` 和 `#e` 查询已知评论对应的撤回事件，核对撤回事件与原评论由同一公钥签名，再更新本地和线上显示。保留撤回记录，避免节点回补时重新显示。已分发的旧 CID 和第三方副本可能仍可访问。 [NIP-09](https://github.com/nostr-protocol/nips/blob/master/09.md)

### 将归档接入发布

Windows 在发布暂存目录中生成每篇文章的 `comments.json`，并把批准公开的内容预渲染到文章 HTML。数据文件保留事件原始签名，供后续校验和迁移。普通站点与导入站点各有暂存入口，两条路径都应写入同一份已保存的评论和显示规则。同步在后台运行，发布使用本地可用的归档。中继故障时显示同步状态，文章发布仍可继续。 [Windows 发布入口](../library_publish.go) · [站点暂存](../internal/publisher/publisher.go) · [导入站点暂存](../internal/migration/public.go)

站长更新归档或隐藏规则后，可以通过现有发布入口生成新站点 CID。已配置 KinPin 的站点沿用现有同步流程，联调时核对托管快照的目标 CID 和该快照内的评论文件。 [KinPin 同步代码](../internal/services/kinpin.go)

## 服务端节点

中继的代码、部署、数据库和运维由独立项目 [KinTalk](https://github.com/eachroot/kintalk) 管理。该项目根目录的 `README.md` 说明如何用 Compose 运行 strfry、配置 Nginx、验收及恢复数据。`trial/` 保留单讨论串 Cloudflare 测试中继。Windows 仓库只保留客户端、网站发布组件和测试快照生成器，构建桌面应用无需检出中继项目。

### 接入独立中继

1. 从文章 HTML 的 `data-comment-config` 取 `topic`，在中继的 `config/topics.txt` 中登记完整标识，或登记站点根地址以接受其下的 UUID 文章。当前锁定的 [strfry 索引](https://github.com/hoytech/strfry/blob/e96f967323b5a8ce375e0f3417d17722d8e15402/src/constants.h) 要求完整标识不超过 255 字节。已发布站点保留原根地址、文章 UUID 和尾斜杠。
2. 先在测试文章上验证新中继的写入、回复、订阅和重启回读。迁移时先转存原始签名事件并核对新旧事件 ID。静态归档只包含已批准的评论，不能代替完整中继备份。
3. 在「插件」启用「Nostr 评论」，打开对应站点设置，将中继改为已验收的 `wss://` 地址，保留评论标识根地址并重新发布。检查站点 CSP 的 `connect-src` 允许该地址。旧快照仍连接旧中继，切换期间需处理旧端新增留言。
4. 关闭 KinPage，在新页面分别用无扩展访客和 NIP-07 签名器留言、回复。用新会话回读，再启动桌面端同步。自建首版仅接收登记范围内的 `kind:1111`，下文的撤回、双节点和自动回补属于后续验收项。

### 自建节点验收

本地已用 Docker 运行独立 strfry，Nginx 分别提供 HTTPS 测试文章和 WSS 中继。两个 Chrome 会话在没有 KinPage 进程时通过 Notebook 文章页完成签名留言和回复，新会话正确回读。Windows 端使用仅对测试进程生效的证书信任设置，通过原同步代码读回并归档 6 条签名事件。另在空卷完成导入和 ID 核对，并将原 Cloudflare 试点的两条已公开归档迁入本地实例，重复执行未新增事件。这些结果限于本机，不代表公网域名、正式证书或异机容灾已经验收。

### 公网部署与后续验收

1. **准备入口。** 用 Linux、Docker Compose 和 Nginx 部署独立的 strfry 服务。官方入口为 `wss://kintalk.eachroot.com/`。配置 DNS、TLS 和 WebSocket Upgrade，验证长连接和重连。[strfry](https://github.com/hoytech/strfry) · [网关部署说明](https://github.com/eachroot/ethna-gateway#部署)
2. **持久化与接入策略。** 锁定已验收的中继版本，把 LMDB 放入独立持久卷。试点手动登记可接受评论的站点与文章标识，开放读取。写入策略核对签名、事件类型、文章作用域和正文大小，限制每 IP、公钥和连接的频率与查询资源。写入节点同步登记规则；站点登记校验与读者的签名分开处理。 [strfry 插件接口](https://github.com/hoytech/strfry/blob/master/docs/plugins.md)
3. **对外能力验证。** 验证 NIP-11 信息入口，以及 NIP-01 的 `EVENT`、`OK`、`REQ`、`EOSE` 和 `CLOSE`。用测试站点写入一条 `kind:1111` 评论，按大写 `#I` 查询。重启容器后，再查同一事件 ID。验证与本站评论匹配且由原作者签名的 `kind:5` 撤回事件能入库并参与节点同步。 [NIP-11](https://github.com/nostr-protocol/nips/blob/master/11.md) · [NIP-01](https://github.com/nostr-protocol/nips/blob/master/01.md)
4. **备份与监控。** 定期导出 JSONL 到另一位置，同时备份节点配置和接入登记。配置磁盘用量、连接数、写入拒绝、读写探测及备份失败告警。用独立测试实例演练导入，校验原事件 ID 和签名仍有效，并检查撤回记录。部署交付包括 Compose、反代配置、写入策略、探测及恢复步骤。 [strfry 导入导出](https://github.com/hoytech/strfry#exporting-data)

### 增加独立节点

正式上线时配置两个可独立运行的中继。主、备节点用独立主机和存储，承担读取和写入。浏览器并行投递同一个签名事件。一个节点回执成功时显示已送达，并记录副本尚未确认的状态。客户端读取两边并按事件 ID 合并。配置节点间补同步或补投递机制，覆盖仅一个节点收到事件的情况，补同步范围包含相关撤回记录。 [strfry 跨节点同步](https://github.com/hoytech/strfry#sync)

迁移节点时，先导入原签名事件和撤回记录，再核对按文章查询的结果，最后更新站点的中继列表并重新发布。节点保留期由运营策略明确，站长可通过 Windows 归档和导出保留自己的副本。发布回退时可以继续提供上一个已核验的网站快照。 [KinPin](https://github.com/eachroot/kinpin)

## 实施顺序与验收

1. **试点网页和节点。** 用一篇文章、一套模板和一个测试中继跑通签名、投递、回执、历史查询和楼中楼。
2. **接入 Windows。** 打通站点开关、收件箱、归档、备份和发布，核对 KinPin 托管快照确实包含新评论。
3. **部署独立节点。** 完成双节点读写、断线回补和异机恢复后扩大模板覆盖。验收访客身份时检查刷新、清除站点数据和沙箱下的临时身份。Windows 内直接回复需要单独验证签名及身份恢复。

| 验收场景 | 通过条件 |
| --- | --- |
| 跨网关与更新 | 两篇文章的评论互不串楼。同一篇文章走 UUID、slug、ENS、IPNS 和 KinPin 入口，换 CID 后仍命中同一个 `#I`。 |
| 签名和重试 | 顶层留言和楼中楼关联正确。签名校验失败的事件不显示。同一事件重复投递仅出现一次，页面能显示各节点回执结果。 |
| 站长离线 | Windows 关闭时读者可留言。Windows 重新打开后能同步该留言并归档。 |
| 主节点故障 | 备用节点能读历史并接收新留言。主节点恢复后补齐事件，重连后列表保持去重。 |
| 全部中继离线 | 公开快照仍可访问时，文章页显示已归档评论。Windows 可带上本地已有归档继续发布文章。 |
| 审核与撤回 | 新版快照和实时列表一致执行隐藏规则。有效撤回能从两路显示中移除原评论，节点恢复或迁移后不会把它带回来。 |
| 归档与恢复 | 原生站点和导入站点均可生成评论归档，KinPin 的快照 CID 与发布结果一致。恢复站点备份或导入中继备份后，原签名事件可验证，文章关联保持一致。 |
| 网关沙箱 | 路径入口可读取静态评论。能签名的公开入口成功完成投递，签名不可用的入口能跳到对应文章的 HTTPS 签名入口。 |

实现合并前从 `windows/` 执行 `bun run check`。引入或变更依赖时同时执行 `bun run security:check`。公网中继、真实网关和节点恢复场景按上表单独记录实测结果。 [仓库检查指引](../../docs/git-workflow.md)
