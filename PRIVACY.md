# KinPage Privacy Policy / 邻页（KinPage）隐私政策

Last Updated / 最后更新日期: 2026-12-31

---

## English

### 1. Overview (Local-First, No Telemetry)

KinPage is a local-first desktop app for writing, reading feeds and publishing decentralized websites in the EachRoot open-source ecosystem. **You can write and read locally without an account or personal details.** KinPage sends no usage telemetry, crash reports or advertising identifiers to EachRoot. If you enable an online service, its operator receives the data needed for that feature.

### 2. Local Data Storage

KinPage stores your sites, articles, drafts, subscriptions, reading history, preferences and IPNS private keys on your device. **Private drafts stay local by default.** Saving a private draft does not publish it or its new attachments. Sending a draft to your desktop, sharing selected text with a remote AI service or publishing an article transmits the content you choose.

### 3. Network Activity & Decentralized Publishing

KinPage connects when you use an online feature. Features you enable can also make background requests to refresh subscriptions, reconnect paired devices or retry pending publications. Saving an article for publication can automatically publish the entire site and its attachments.

- **IPFS / IPNS Publishing**: When you run the bundled local Kubo node or publish a site, your published site files, attachments, and IPNS records are shared over the public peer-to-peer IPFS network, where published content is publicly accessible by design.
- **Kubo DNS queries** use [Cloudflare DNS over HTTPS](https://developers.cloudflare.com/1.1.1.1/encryption/dns-over-https/) by default on the public IPFS network. The resolver receives the domain names Kubo looks up for DNSLink and peer addresses. Domain-specific resolvers take precedence. You can [change the resolver or use system DNS](windows/README.md#节点状态与本地网关).
- **Feed, ENS & Web Reading**: When you follow or refresh RSS, Atom, JSON Feed, website homepages, IPNS, or ENS (`.eth`) sites, or open an original webpage view, KinPage connects directly to those third-party websites, your configured public IPFS gateways, or ENS resolvers.
- **Optional Third-Party Integrations**: Only when explicitly configured by you (such as Cloudflare Pages, SSH/rsync, Pinnable, Filebase, `dWebServices.xyz`, Plausible, Telegram, X, or a local/remote AI endpoint) does KinPage send your requested content or prompts directly to those services, which are governed by their own privacy policies.

### Optional EachRoot services

- **KinLink** forwards pairing requests, device credentials, submitted drafts, images and task receipts over HTTPS and WSS. The operator can see those requests. Use a trusted relay or host your own. The desktop stores device authorizations and publishing tasks. Revoke devices in Mobile Remote and disable the connection to stop relaying.
- **KinPin** receives your site identifier, public source, site token and publishing status requests. Signing in to the hosted console uses a Google, GitHub or wallet identity. The host keeps account associations and pinned public snapshots. Manage the site and its credentials in the console. Disconnecting the desktop does not remove hosted copies.
- **KinTalk** connects readers to the configured Nostr relay to fetch public discussions. In the updated widget, posting as a guest creates a signing identity in the browser for the current site. Scripts on that site can access local data. Clearing site data loses this identity. A temporary guest lasts only on this page. Readers may instead select their own Nostr signer. Reading alone creates no guest identity. The relay stores public comments, replies, signing public keys and discussion identifiers. A site can also publish an archive. Turning comments off and republishing removes the widget from the new pages. Existing signed events and public copies can remain available.

### 4. Backups & Key Security

Exported `.planet` backup archives contain unencrypted IPNS private keys. You are solely responsible for keeping your backups private and secure.

### 5. Changes & Contact

Updates to this policy will be published in this repository. For privacy questions, please open an issue at:

https://github.com/eachroot/kinpage/issues

---

## 简体中文

### 1. 总体原则（本地优先，无遥测）

邻页（KinPage）是 EachRoot（森邻）开源生态中一款本地优先的桌面写作、订阅阅读与去中心化发布工具。**本地写作和阅读无需注册账号或提供个人身份信息。** KinPage 不向 EachRoot 发送使用统计等遥测数据、崩溃报告或广告标识。启用联网服务时，运营方会接收相应功能所需的数据。

### 2. 本地数据存储

KinPage 在您的设备上保存站点、文章、草稿、订阅列表、阅读记录、界面偏好和 IPNS 私钥。**私有草稿默认仅保留在本机。** 保存私有草稿不会发布正文或新增附件。向桌面交稿、将选定文字发送给远程 AI 服务或发布文章时，您选择的内容会通过网络传输。

### 3. 网络连接与去中心化发布

您使用在线功能时，KinPage 会发起网络请求。已启用的功能也可能在后台联网，刷新订阅、重连已配对设备或重试未完成的发布任务。将稿件保存为待发布的文章时，应用可能自动发布整个站点及其附件。

- **IPFS / IPNS 发布**：当您启用内置 Kubo 节点或点击「发布」时，您所发布站点的公开内容、媒体附件及 IPNS 记录将同步至公开的点对点 IPFS 网络；公开网络上的内容可被其他节点访问与缓存。
- **Kubo 域名解析**默认在 IPFS 主网上通过 [Cloudflare 的 DNS over HTTPS 服务](https://developers.cloudflare.com/1.1.1.1/encryption/dns-over-https/) 查询 DNSLink 和节点地址中的域名。解析服务会收到查询的域名。专用域名解析设置优先，您也可以[更换解析服务或使用系统 DNS](windows/README.md#节点状态与本地网关)。
- **订阅与网页阅读**：当您订阅或刷新 RSS、Atom、JSON Feed、网站首页、IPNS 或 ENS（`.eth`）站点，或切换查看原网页时，应用会直接向目标网站、您选择的公共 IPFS 网关或 ENS 解析服务发起请求。
- **可选第三方集成**：仅当您手动配置并启用第三方服务（如 Cloudflare Pages、SSH/rsync、Pinnable、Filebase、`dWebServices.xyz`、Plausible、Telegram、X 或本地/远程 AI 接口）时，应用才会将您指定的内容或提问直接发送至对应服务，相关数据处理受该第三方自身的隐私政策约束。

### 可选的 EachRoot 服务

- **KinLink** 通过 HTTPS 和 WSS 转发配对请求、设备凭据、您确认提交的正文和图片，以及任务回执。中继运营者可以看到请求内容，请选用可信服务或自行部署。设备授权和发布任务由桌面保存。可在「手机远程」撤销设备并停用连接。
- **KinPin** 接收站点标识、公开来源、站点令牌和发布状态查询。登录官方控制台时可选 Google、GitHub 或钱包。服务端保存账号关联和固定的公开快照。请在控制台管理站点与凭据，断开桌面连接不会删除托管副本。
- **KinTalk** 让读者的浏览器连接所选 Nostr 中继读取公开讨论。只有当您第一次以访客身份发言时，新版组件才会在浏览器中为本站创建访客身份，同源脚本可访问本地数据。清除站点数据将失去该身份。临时访客身份只在当前页面有效。您也可以选择自己的 Nostr 签名器。仅阅读不会创建访客身份。中继保存公开评论、回复、签名公钥和讨论标识，站主也可以发布归档。关闭评论并重发后，新页面将不再加载组件，已有签名事件和公开副本仍可能存在。

### 4. 备份与私钥安全

导出的 `.planet` 备份文件包含未加密的 IPNS 私钥，请您妥善保管，切勿上传至公开网盘或代码仓库。

### 5. 隐私政策更新与联系方式

如果功能变化涉及隐私政策，我们会在本仓库公布修订后的政策。如有隐私相关问题，请通过 GitHub Issues 联系我们：

https://github.com/eachroot/kinpage/issues
