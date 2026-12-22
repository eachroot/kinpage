# EachRoot（森邻）生态说明

> **各有天地，自在相邻。**
>
> *Rooted in you. Connected by choice.*

EachRoot（森邻，繁体写作「森鄰」）是一个围绕个人数字空间的开源生态。每个人都应当能够掌握自己的身份、数据和内容，选择在哪里发布、与谁连接，也能带着自己的内容迁往别处。

你可以用 **KinPage（邻页）** 在本地写作，生成静态网站，发布到 IPFS 或部署到自己的服务器。站点文件和发布密钥由你保管。需要在手机上交稿时，用 **KinLink（邻通）** 连接自己的设备。想让电脑关机后网站仍有在线副本，可以选用 **KinPin（邻存）**。读者可以通过 **Ethna Gateway** 打开网站，用 **KinTalk（邻语）** 在文章下留言。

[品牌规范](#品牌名称怎么写) · [七个仓库](#产品命名与项目分工) · [域名分配](#域名分配) · [现有服务地址](#现有服务地址) · [切换顺序](#切换顺序与验收) · [发布流程](#一篇文章从草稿到回复) · [静态网站接入评论](#给已有静态网站加评论)

## 品牌名称怎么写

**EachRoot（森邻）** 是开源生态的总称。**Kin** 系列面向个人和站主。**Ethna** 是公共基础设施的名称。各产品可以独立使用，也可以与其他实现同一协议的工具搭配。

| 对外名称 | 中文名 | 一句话介绍 |
| --- | --- | --- |
| **KinPage** | 邻页 | 在自己的设备上写作、阅读和发布网站 |
| **KinPin** | 邻存 | 为 IPFS 站点保留并核验在线副本 |
| **KinTalk** | 邻语 | 给静态网页添加基于 Nostr 的留言和回复 |
| **KinLink** | 邻通 | 配对自己的设备，从手机向桌面交稿并查看发布结果 |

- **拼写**　EachRoot 的 E 和 R 大写。Kin 系列将 Kin 与英文单词连写，两个部分的首字母都大写。正文和标题都用同一写法。中文首次介绍可写「KinPage（邻页）」，后文可简称「邻页」。
- **平台**　桌面产品用 KinPage，需区分平台时写 KinPage for Windows。移动客户端全称 KinPage Mobile（邻页移动端），小屏应用图标下可用 KinPage 或「邻页」。两个客户端属于同一产品。
- **功能入口**　KinPage 的「Nostr 评论」使用 KinTalk，「手机远程」使用 KinLink。操作指南引用实际菜单文字，在功能说明中标明产品名。设备协同和设备中继统一叫 KinLink，评论服务统一叫 KinTalk，嵌入网页的评论组件叫 KinTalk-kit。Ethna 用于公共网关和 DNS。
- **项目归属**　项目介绍、官网和 README 可以写「KinPage 是 EachRoot（森邻）的开源写作与发布工具」或 “KinPage is part of EachRoot.” 站主自行发布的内容和自托管实例保留自己的名称。
- **技术标识**　应用以 `org.eachroot` 为命名空间。代码里的产品名保留词首大写，例如 `KinPinSite`。仓库名、域名和包路径用小写，例如 `eachroot/kinpage`。产品页和脚本引用同一套名称。

### 应用与协议标识

| 场景 | 统一标识 |
| --- | --- |
| KinPage 桌面端 | Windows 独立安装版与更新清单使用 `org.eachroot.kinpage`，主程序为 `KinPage.exe`。Microsoft Store 沿用既有产品 `puremixai.KinPage`、发布者显示名 `PureMixLab` 和启动标识 `Kinpage`。两种渠道均显示 KinPage |
| KinPage Mobile | Android 应用 ID 与源码命名空间为 `org.eachroot.kinpage.mobile`，调试包追加 `.debug` |
| KinPin | 服务进程与 Compose 项目为 `kinpin`，环境变量使用 `KINPIN_*`，接口头使用 `X-KinPin-*` |
| KinTalk | 服务仓库为 `eachroot/kintalk`，网页组件 KinTalk-kit 的包名为 `@eachroot/kintalk-kit`，桌面插件 ID 为 `kinpage.kintalk`，文章页挂载点使用 `data-kintalk-comments`，随站点发布的脚本为 `kinpage-plugins/kintalk/comments.js` |
| KinLink | 桌面插件 ID 为 `kinpage.kinlink`，配对链接使用 `kinlink://pair`，发布任务使用 `X-KinLink-Desktop-Id` 指定目标桌面 |

## 产品命名与项目分工

四个产品由七个源码仓库共同实现。KinLink 横跨桌面端、移动端和设备中继。KinTalk-kit 默认连接 KinTalk 评论服务，也能连接兼容的自建中继。[KinPage](https://kinpage.eachroot.org/)、[KinPin](https://kinpin.eachroot.org/)、[KinTalk](https://kintalk.eachroot.org/) 和 [KinLink](https://kinlink.eachroot.org/) 的独立官网均由 GitHub Pages 托管。配置客户端或网站时，请使用[现有服务地址](#现有服务地址)。

| 产品或服务 | 现有源码仓库 | 用途 | 产品入口 |
| --- | --- | --- | --- |
| **KinPage · 邻页** | [kinpage](https://github.com/eachroot/kinpage) | 在 Windows 上管理资料库、写作、阅读、生成站点并查看各目标的发布结果 | [kinpage.eachroot.org](https://kinpage.eachroot.org/) |
| **KinPage Mobile · 邻页移动端** | [kinpage-mobile](https://github.com/eachroot/kinpage-mobile) | 在 Android 上离线写稿、读订阅，确认后交给桌面发布 | 与桌面端共用 [kinpage.eachroot.org](https://kinpage.eachroot.org/) |
| **KinPin · 邻存** | [kinpin](https://github.com/eachroot/kinpin) | 固定并核验整站文件，提供托管网址与历史快照 | [kinpin.eachroot.org](https://kinpin.eachroot.org/) |
| **KinTalk-kit · 网页评论组件** | [kintalk-kit](https://github.com/eachroot/kintalk-kit) | 在静态文章页运行 `comments.js`，让读者签名留言和回复 | [kintalk.eachroot.org](https://kintalk.eachroot.org/) |
| **KinTalk · 邻语** | [kintalk](https://github.com/eachroot/kintalk) | 存储公开的 Nostr 签名事件，按文章提供查询和实时订阅 | 与评论组件共用 [kintalk.eachroot.org](https://kintalk.eachroot.org/) |
| **KinLink · 设备中继** | [kinlink](https://github.com/eachroot/kinlink) | 转发手机与在线桌面之间的工作区查询、发布请求和回执 | KinLink 产品页 [kinlink.eachroot.org](https://kinlink.eachroot.org/) |
| **Ethna Gateway / Ethna DNS** | [ethna-gateway](https://github.com/eachroot/ethna-gateway) | 公共网关提供浏览器访问，解析服务负责把 ENS 内容记录转换为 DNSLink 记录 | 沿用 [ethna.me](https://ethna.me/) |

## 域名分配

**`eachroot.org` 和 `eachroot.com` 已在 Spaceship 注册，DNS 解析由 Cloudflare 管理。** 官网和四个产品入口已上线，业务服务仍使用[现有服务地址](#现有服务地址)，源码见 [EachRoot 开源组织](https://github.com/eachroot)。

| 访问目的 | 域名 | 用途 |
| --- | --- | --- |
| 了解项目、获取软件、参与贡献 | **`eachroot.org`** | 开源生态官网、产品介绍、文档、社区、插件和主题目录 |
| 使用 EachRoot 运营的服务 | **`*.eachroot.com`** | 登录、控制台、业务 API、IPFS 直连、评论中继、设备协同、官方资源分发 |
| 读取公开内容和解析名称 | **`ethna.me` 及其子域** | ENS、IPNS、DNSLink、KinPin 托管站点与快照 |

例如，站主在 KinPin 点击「立即同步」时，管理 API 和 IPFS 直连都使用 `kinpin.eachroot.com`。读者通过 `ethna.me` 下的公开地址浏览文章。留言时，网页连接 `kintalk.eachroot.com` 或站主选择的自建中继。

### 开源网站与官方服务

产品子域统一使用完整英文名的小写形式。`.org` 用于产品介绍、下载和文档，`.com` 用于官方服务。KinPin 和 KinLink 已启用新地址，接入时请使用[现有服务地址](#现有服务地址)。

| 入口 | 地址 | 用途与进度 |
| --- | --- | --- |
| 生态主页 | `eachroot.org` | `www.eachroot.org`、`eachroot.com` 和 `www.eachroot.com` 已永久跳转到主站，保留路径和查询参数。业务子域独立响应 |
| KinPage 官网 | `kinpage.eachroot.org` | 桌面端与 KinPage Mobile 共用入口。[英文首页](https://kinpage.eachroot.org/) 和[中文首页](https://kinpage.eachroot.org/zh/) 由 `eachroot/kinpage` 仓库发布 |
| KinPin 官网 | `kinpin.eachroot.org` | 独立产品介绍，登录和管理使用 `kinpin.eachroot.com` |
| KinTalk 官网 | `kintalk.eachroot.org` | [评论接入指南](https://kintalk.eachroot.org/zh/#guide)和[在线体验](https://kintalk.eachroot.org/zh/#demo)，网页组件 KinTalk-kit 共用入口 |
| KinLink 官网 | `kinlink.eachroot.org` | [设备配对指南](https://kinlink.eachroot.org/zh/#guide)、[交稿与发布](https://kinlink.eachroot.org/zh/#how) |
| 文档中心 | [docs.eachroot.org](https://docs.eachroot.org/zh/) | 中英文使用指南、自建服务、开发与协议说明、故障排查 |
| 开源社区 | `community.eachroot.org` | 预留。当前通过 [EachRoot 的 GitHub 仓库](https://github.com/eachroot)反馈问题、参与开发 |
| 服务状态 | [status.eachroot.org](https://status.eachroot.org/zh/) | 查看公开服务的检查结果、按 UTC 汇总的历史记录和故障恢复情况。检查不涉及账号登录、实际配对和发文 |
| 扩展目录 | `plugins.eachroot.org`、`themes.eachroot.org` | 浏览插件和主题 |
| KinPage 服务 | `kinpage.eachroot.com` | 预留。桌面端和移动端共用 KinPage 产品名 |
| KinPin 工作台 | `kinpin.eachroot.com` | 开通、登录、站点管理、API 和 IPFS 直连 |
| KinTalk 评论中继 | `kintalk.eachroot.com` | 浏览器用 WSS 收发公开评论和回复，客户端可用 HTTPS 读取 NIP-11 信息 |
| KinLink 设备中继 | `kinlink.eachroot.com` | 手机通过 HTTPS 配对和交稿，桌面通过 WSS 保持连接，沿用 `/remote/v1/` 协议 |
| 资源分发 | `cdn.eachroot.com` | 版本化的公共脚本及静态文件，提供 `/kintalk/v1/comments.js` |
| 预留服务 | `api.eachroot.com`、`auth.eachroot.com` | 分别预留给跨产品 API 和统一认证。公开服务状态请查看 `status.eachroot.org` |

每个产品可以直接提供自己的 API。KinPin 的同步接口由 `kinpin.eachroot.com` 提供，无需再经过 `api.eachroot.com`。阅读站点、运行本地客户端、连接自建节点和使用 Nostr 身份留言都无需 EachRoot 统一账号。

### 以 KinPin 为例

Alice 用 `alice.eth` 发布网站，并在 KinPin 登记站点名 `alice`。各入口的用途如下。

| 谁在使用 | 操作 | 目标地址 |
| --- | --- | --- |
| 站主 | 阅读托管文档 | `kinpin.eachroot.org` |
| 站主 | 登录工作台 | `kinpin.eachroot.com/console` |
| 发布工具 | 登记站点、请求同步 | `POST https://kinpin.eachroot.com/api/v1/sites`、`POST https://kinpin.eachroot.com/api/v1/sites/alice/sync` |
| 发布端与 KinPin 节点 | 建立 IPFS 直连，让 KinPin 拉取整站文件 | `wss://kinpin.eachroot.com/` |
| 读者 | 通过 ENS、托管名或快照访问文章 | `alice.ethna.me`、`alice--pin.ethna.me`、`alice--<快照编号>--pin.ethna.me` |

托管名与 ENS 名可以不同。公开站点、网关与快照地址都不承载官方登录、OAuth 回调或管理 API。浏览个人文章时不需要把站点令牌交给读者。

### 个人站点由站主掌握

**发布个人站点无需申请 EachRoot 账号或子域名。** 站主可以用自己的 IPNS 名称持续发布，给站点绑定自己控制的 ENS 名称，或用独立域名指向自己选择的服务器。

例如，Alice 把 `alice.eth` 的内容记录指向她的 IPNS 名称。读者可以通过 `alice.ethna.me` 打开网站，也可以换用其他支持该名称的网关。更换网关时，访问网址会变，Alice 仍能用原来的密钥更新同一个 IPNS 名称。若要更换托管服务，先确认新节点已保留并能提供完整站点，再停用旧副本。

`eachroot.me` 仅作品牌保护备选。个人站点无需挂在统一的博客域名下。

### 现有服务地址

下表左侧的现用地址可用于配置。右侧列出目标地址和待完成的工作，便于逐项核对。

| 功能 | 现用地址 | 切换目标 |
| --- | --- | --- |
| ENS、IPNS 网关 | [ethna.me](https://ethna.me/)、`<名称>.ethna.me`、`ethna.me/ipns/<名称>/` | 保持。单级 ENS 用子域，多级 ENS 和原生 IPNS 可走路径 |
| IPFS 内容寻址 | 根域尚未开放 CID 路径 | 预留 `ethna.me/ipfs/<CID>/`，待网关支持后再提供给用户 |
| DNSLink 解析 | `dns.ethna.me/dns-query` | 保持，供 Kubo 等客户端查询 |
| KinPin 管理与直连 | [kinpin.eachroot.com](https://kinpin.eachroot.com/console)、`wss://kinpin.eachroot.com/` | HTTPS 用于登录和管理，WSS 用于 IPFS 节点直连 |
| KinPin 托管 | `<slug>--pin.ethna.me`、`<slug>--<快照编号>--pin.ethna.me` | 保持，分别读取已核验站点与指定快照 |
| KinTalk 演示与接入指南 | [kintalk.eachroot.org](https://kintalk.eachroot.org/zh/#guide) | 中英文演示共用固定的文章讨论标识 |
| KinTalk-kit 托管脚本 | `https://cdn.eachroot.com/kintalk/v1/comments.js` | 普通网页引入 CDN 脚本，KinPage 发布站点本地脚本 |
| Nostr 评论中继 | `wss://kintalk.eachroot.com/` | 保持，HTTPS 根路径继续提供 NIP-11 中继信息 |
| KinLink 设备中继 | `https://kinlink.eachroot.com` | 如使用已停用的官方中继，请先核对待交稿件和已受理的任务，再在桌面选择 `https://kinlink.eachroot.com`，用手机扫描新二维码重新配对。自建中继地址由使用者选择。 |

### 切换顺序与验收

1. **核验官网和产品入口。** 四个旧短域名以 301 跳转到对应的完整产品域名。四个产品官网均由 GitHub Pages 托管，使用独立域名并强制 HTTPS。
2. **核验 KinPin。** 用 `kinpin.eachroot.com` 登录并验证 [IPFS 直连](../windows/internal/services/kinpin.go)。发布后核对根 CID、ENS、托管网址及快照。
3. **核验 KinLink。** 旧官方中继已停用。切换时先核对待交稿件和在途任务，在测试桌面上连接新中继。中继地址参与[桌面连接身份的计算](../windows/internal/remoteworkspace/host.go)，手机需要扫描新的二维码。验证交稿、断线重试、任务回执和撤销授权，见[手机协同发布](../windows/docs/mobile-publish-tasks.md#联调)。
4. **核验 KinTalk-kit 托管脚本。** 核对 CDN、组件构建产物和 KinPage 本地脚本的 SHA-256。用普通静态页和 KinPage 文章分别测试留言、回复、重载和桌面离线阅读。保持讨论标识与 Nostr 中继独立，见[评论接入说明](../windows/docs/decentralized-comments.md#站点本地脚本与普通静态网站)。

官方 API 和 WebSocket 直接连接目标主机。使用旧版脚本或中继的站点应更新设置，保留原讨论标识并重新发布。自建地址由使用者选择。

## 七个项目如何配合

下图展示一条从手机交稿到读者留言的路径。站主也可以直接在桌面写作。虚线表示可选的托管、部署或归档路径。

```mermaid
flowchart TB
    Mobile["KinPage Mobile · 邻页移动端"] -->|KinLink 确认交稿| Remote["KinLink · 设备中继"]
    Remote -->|转交在线桌面| Desk["KinPage · 写作与发布"]
    Desk -->|发布静态站点| Site["IPFS 版本与 IPNS 名称"]
    Site -->|解析并读取| Gateway["自选 IPFS 网关，如 Ethna Gateway"]
    Site -.->|固定并核验| Pin["KinPin · 在线快照"]
    Pin -.->|Ethna 可读取匹配的快照| Gateway
    Gateway --> Page["读者浏览器 · HTTPS 文章页"]
    Pin -.->|托管网址| Page
    Desk -.->|部署| Web["Cloudflare Pages 或 SSH 站点"]
    Web -.-> Page
    Page -->|启用评论时加载| Widget["KinTalk-kit · 网页评论"]
    Widget <-->|签名留言与实时回复| Relay["KinTalk · 评论服务"]
    Relay -.->|站主同步并选择归档| Desk
```

## 一篇文章从草稿到回复

### 1. 在手机上写，在桌面上发布

假设你在途中写了《周末手记》。没有网络也可以编辑 Markdown 草稿、添加配图或阅读之前缓存的文章。手机和桌面各自保存本机内容，只有确认发布后，手机才提交这篇稿件。

1. 在电脑上打开 KinPage，进入「设置 → 更多设置 → 插件」，启用「手机远程」。打开插件设置，连接中继并生成配对二维码。然后在 Android 手机上的 KinPage Mobile 中打开「设置 → 桌面连接 → 与电脑配对」扫码。
2. 手机上选择桌面和目标站点，确认发布。手机通过 HTTPS 联系二维码指定的中继（默认 `kinlink.eachroot.com`），桌面主动建立 WSS 连接。中继在内存中转发请求，不持久保存稿件或任务。转发服务会接触请求内容，应选用可信的中继。
3. 桌面离线时可选「桌面上线后发布」，手机保留待交稿件并安排重试。桌面受理后，任务进入两端可查的[共享发布队列](../windows/docs/mobile-publish-tasks.md)。回执丢失可按原操作 ID 找回任务。

手机不用运行 IPFS 节点。生成站点、使用发布密钥、调用 Kubo 和核对托管结果都由 Windows 完成。直接在桌面写稿可以跳过配对。已有可信 HTTPS 入口的部署也可以用[本地 API 手动连接](../windows/docs/mobile-publish-tasks.md#手动连接)，扫码配对无需开启该监听。

### 2. 给文章一个关机后仍可打开的网址

桌面端用文章、图片和样式文件生成静态站点。使用 IPFS 发布时，**CID** 标识这一版文件，**IPNS** 给不断更新的站点一个稳定名称。可选的 **ENS** 让读者用 `puremix.eth` 这样的名称找到对应内容。

| 你想做什么 | 具体做法 | 怎样判断成功 |
| --- | --- | --- |
| 让读者用浏览器访问 | 在 [ethna.me](https://ethna.me/) 输入名称。单级 ENS 可分享 [puremix.ethna.me](https://puremix.ethna.me/)，原生 IPNS 和多级 ENS 可走 `/ipns/<名称>/` 路径 | 在浏览器打开文章并检查图片和样式。网关缓存可能被回收 |
| 让在线节点保留整站 | 在 [KinPin 开通页](https://kinpin.eachroot.com/activate) 登记 ENS 或 IPNS 来源，把站点令牌填入「站点设置 → 发布与固定 → 服务」 | 查看发布任务或 [KinPin 工作台](https://kinpin.eachroot.com/console)，确认已核验快照的根 CID **等于本次发布的 CID** |
| 沿用单级 ENS 的网关网址 | 在 KinPin 开启「通过公共网关提供已核验版本」，保持 ENS 内容记录指向同一来源 | 有匹配快照时网关优先使用它。否则按当前名称记录解析。原生 IPNS 也可直接分享 KinPin 的托管网址 |
| 使用现有网站空间 | 把生成的站点部署到 Cloudflare Pages 或通过 SSH/rsync 上传到自己的服务器 | 打开目标站点的 HTTPS 文章地址。此路径可独立于 KinPin 和 Ethna 使用 |

[DNSLink 解析器](https://dns.ethna.me/dns-query?name=_dnslink.puremix.eth&type=TXT) 属于 Ethna 网关项目。它把 ENS 的内容记录转换成 Kubo 可查询的 DNSLink 记录。通过 IPNS 名称访问时，除了要有在线节点提供文件，还要保持 IPNS 记录有效。

KinPin 递归固定站点，核验数据块和首页，核验通过才切换托管版本。**收到同步回执时，线上仍可能是上一版。** 如果用本机作为唯一内容来源，请等本次核验完成再关机。

### 3. 读者直接在文章页留言

在「设置 → 更多设置 → 插件」启用「Nostr 评论」，为目标站点选择内置模板，例如 Notebook。在「站点设置 → Nostr 评论」勾选「在发布的网站上开放评论」，保存并重新发布。没有 IPNS 的站点要填写固定的 HTTPS 评论标识根地址。

- **打开文章**时，浏览器加载随站点发布的 `kinpage-plugins/kintalk/comments.js`。KinPage 自动把脚本放在文章页的 `body` 末尾，无需手工添加。
- **阅读讨论**时，组件默认连接 `wss://kintalk.eachroot.com/`。只读无需签名，也不会创建访客身份。
- **留言或回复**时，新版组件默认使用访客身份，无需安装插件。首次发言时，浏览器为本站创建访客身份并在本地签名。读者也可用自己的 NIP-07 签名器确认签名。浏览器将签名事件直接发送给评论中继。KinTalk 通过 Go 写入策略检查事件，由 strfry 保存通过检查的公开留言和回复。旧站点需更新随站脚本并重新发布才能使用访客功能。
- **保留讨论**时，站主可以在桌面端同步评论，选择哪些评论可以归档、哪些需要隐藏，再重新发布站点。批准的内容随 HTML 一起提供，中继暂时不可达时仍可阅读这些归档。隐藏只改变本站的展示，已公开的事件可能仍在其他副本中。

设备中继 KinLink 只把交稿请求转发给在线的桌面端。评论服务 KinTalk 会保存公开事件。退出桌面端后，电脑就无法接收新稿件，已经发布的网页仍可以连接评论中继。更换域名时保留原文章讨论标识，更换中继时另行迁移历史。详见[评论接入与归档](../windows/docs/decentralized-comments.md)。

## 给已有静态网站加评论

如果网站使用 HTTPS，请在文章模板的正文后插入下面这行代码。每页只需添加一次。可以先看[接入示例](https://kintalk.eachroot.org/zh/#demo)。

```html
<script src="https://cdn.eachroot.com/kintalk/v1/comments.js" defer></script>
```

这条路径只用到网页组件和兼容的 Nostr 中继。站点可自托管脚本，用 `data-relay` 指向自建中继。默认按文章规范网址区分讨论，仅靠查询参数区分文章的网站应为每篇提供独立的 canonical 或明确的 `data-topic`。KinPage 生成的评论页已有本地脚本，请勿重复引入。

## 桌面插件与相关项目

- **内置插件**与桌面一同安装。灵感收集箱可从随手记或链接创建站点草稿。「发布任务」始终启用。「本地 API」「手机远程」「Nostr 评论」可单独配置。第三方插件包安装与外部运行时仍属[应用插件设计](../windows/docs/application-plugin-system.md)范围。
- **其他集成**按需选用。Pinnable、Filebase 提供其他固定方式，Telegram 和 X 用于文章同步，Plausible 用于访问统计。详见 [Windows 使用指南](../windows/README.md)。
- **[Planet](https://github.com/Planetable/Planet)** 是 macOS 上游项目。邻页保留部分模板并支持 `.planet` 备份导入导出。[PureKit](https://github.com/puremixlab/purekit) 是同样基于 MyGo 的 Go 界面组件库。两者都无需随邻页安装。

维护评论组件时，从 [KinTalk-kit](https://github.com/eachroot/kintalk-kit) 构建 `dist/comments.js`，同步到 KinPage 的 [web/comments.js](../windows/internal/nostrcomments/web/comments.js) 与中继仓库的 [deploy/v1/comments.js](https://github.com/eachroot/kintalk/blob/main/deploy/v1/comments.js)，并核对三份 SHA-256。已发布站点要重新发布才能更新本地副本。

## 开源组织与后续方向

七个项目由 [EachRoot GitHub 组织](https://github.com/eachroot) 维护。可以从[产品与仓库对照表](#产品命名与项目分工)找到相应的代码、安装说明和问题跟踪入口。

未来还可以围绕个人空间探索自主数字身份（Identity）、个人数据空间（Vault）、社交网络（Network）和个人 AI 助手（Agent）。这些方向尚未作为独立产品推出。
