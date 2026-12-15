# EachRoot（森邻）生态说明

> **各自扎根，彼此为邻。**
>
> *Rooted in you. Connected by choice.*

EachRoot（森邻，繁体写作「森鄰」）是一个围绕个人数字空间的开源生态。每个人都应当能够掌握自己的身份、数据和内容，选择在哪里发布、与谁连接，也能带着自己的内容迁往别处。

你可以用 **KinPage（邻页）** 在本地写作，生成静态网站，发布到 IPFS 或部署到自己的服务器。站点文件和发布密钥由你保管。你可以自己运行节点，也可以选用 **KinPin** 保留在线副本，通过 **Ethna** 等网关让读者用浏览器访问。

[产品命名](#产品命名与项目分工) · [域名分配](#域名分配) · [现有服务地址](#现有服务地址) · [发布流程](#一篇文章从草稿到回复) · [静态网站接入评论](#给已有静态网站加评论)

## 产品命名与项目分工

**EachRoot** 是整个生态的名字。**Kin 系列**面向个人和站点作者，覆盖写作、托管、评论和设备互联。**Ethna** 提供网关和域名解析。用户可以单独选用其中一项，例如给已有静态网站添加评论。

下表列出各产品的源码仓库和介绍入口。配置客户端或网站时，请使用[现有服务地址](#现有服务地址)。

| 产品或服务 | 源码仓库 | 用途 | 产品入口 |
| --- | --- | --- | --- |
| **KinPage · 邻页** | [kinpage](https://github.com/eachroot/kinpage) | 在 Windows 上管理资料库、写作、阅读、生成站点并查看各目标的发布结果 | `kinpage.eachroot.org` |
| **KinPage Mobile · 邻页移动端** | [kinpage-mobile](https://github.com/eachroot/kinpage-mobile) | 在 Android 上离线写稿、读订阅，确认后交给桌面发布 | 与桌面端共用 `kinpage.eachroot.org` |
| **KinPin · 邻存** | [kinpin](https://github.com/eachroot/kinpin) | 固定并核验整站文件，提供托管网址与历史快照 | `kinpin.eachroot.org` |
| **KinTalk · 邻语** | [kintalk](https://github.com/eachroot/kintalk) | 提供 Nostr 评论服务，保存签名留言和回复，支持按文章查询与实时订阅 | `kintalk.eachroot.org` |
| **KinTalk-kit · 网页评论组件** | [kintalk-kit](https://github.com/eachroot/kintalk-kit) | 在静态文章页运行 `comments.js`，让读者签名留言和回复 | 与 KinTalk 共用 `kintalk.eachroot.org` |
| **KinLink · 设备协同** | [kinlink](https://github.com/eachroot/kinlink) | 在已配对的手机与桌面之间转发工作区查询、发布请求和回执 | `kinlink.eachroot.org` |
| **Ethna Gateway · 开放网关** | [ethna-gateway](https://github.com/eachroot/ethna-gateway) | Ethna Gateway 提供浏览器访问，Ethna DNS 负责把 ENS 内容记录转换为 DNSLink 记录 | 沿用 [ethna.me](https://ethna.me/) |

## 域名分配

四个产品均有独立官网。[KinLink 配对指南](https://kinlink.eachroot.org/zh/#guide)介绍如何连接手机与桌面，[KinTalk 接入指南](https://kintalk.eachroot.org/zh/#guide)介绍如何添加文章评论。仓库改名不改变客户端、网页脚本和已配对设备使用的服务地址。例如，使用 KinTalk-kit 托管脚本的文章页仍从 `comments.ethna.me` 加载脚本。

| 根域名 | 分工 | 启用计划 |
| --- | --- | --- |
| `eachroot.org` | 开源生态官网，介绍理念、产品、文档与社区 | 优先建设首页和上表中的产品页 |
| `eachroot.com` | 账号、管理和中心化 API 的规划入口 | 各服务完成迁移前继续使用现有地址 |
| `eachroot.dev` | 面向开发者的文档和工具 | 随开发接口与插件能力开放而启用 |
| `ethna.me` | 网关、解析、托管和中继 | 保留现有入口及兼容地址 |

`eachroot.me` 仅作为品牌保护的备选域名，不规划统一的个人博客子域名。

### 产品官网与服务地址

产品官网和官方服务都用完整的小写产品名。`.org` 提供介绍、下载和文档，`.com` 用于官方服务。KinLink 和 KinPin 已启用官方服务。已有配置可继续使用原地址，详见[现有服务地址](#现有服务地址)。

| 产品 | 官网 | 规划服务域名 | 用途 |
| --- | --- | --- | --- |
| KinPage | [kinpage.eachroot.org](https://kinpage.eachroot.org/) | `kinpage.eachroot.com` | 预留，桌面版和移动版共用产品入口 |
| KinPin | [kinpin.eachroot.org](https://kinpin.eachroot.org/) | `kinpin.eachroot.com` | 登录、工作台和站点管理 API |
| KinTalk | [kintalk.eachroot.org](https://kintalk.eachroot.org/) | `kintalk.eachroot.com` | 预留给站主管理，网页组件 KinTalk-kit 共用产品入口 |
| KinLink | [kinlink.eachroot.org](https://kinlink.eachroot.org/) | `kinlink.eachroot.com` | 手机与桌面之间的设备中继 |

公共网关、DNSLink、托管网址、快照、IPFS 节点直连和 Nostr 评论中继沿用 `ethna.me`。产品官网和服务分开部署，站主仍可自建服务。

### 个人站点由站主掌握

**发布个人站点无需申请 EachRoot 账号或子域名。** 站主可以用自己的 IPNS 名称持续发布，给站点绑定自己控制的 ENS 名称，或用独立域名指向自己选择的服务器。

例如，Alice 把 `alice.eth` 的内容记录指向她的 IPNS 名称。读者可以通过 `alice.ethna.me` 打开网站，也可以换用其他支持该名称的网关。更换网关时，访问网址会变，Alice 仍能用原来的密钥更新同一个 IPNS 名称。若要更换托管服务，先确认新节点已保留并能提供完整站点，再停用旧副本。

### 文档、社区与开发者入口

以下地址按功能开放进度启用，目前仅用于规划。

| 受众 | 规划入口 | 用途 |
| --- | --- | --- |
| 用户与站主 | `docs.eachroot.org`、`status.eachroot.org` | 使用指南、公共服务状态 |
| 创作者 | `plugins.eachroot.org`、`themes.eachroot.org` | 浏览插件和站点主题 |
| 社区成员 | `community.eachroot.org` | 交流与参与开源协作 |
| 应用开发者 | `api.eachroot.dev`、`sdk.eachroot.dev` | 开放接口与开发工具包 |
| 插件和协议开发者 | `plugins.eachroot.dev`、`protocol.eachroot.dev`、`playground.eachroot.dev` | 开发插件、查阅协议和测试接入 |

### 现有服务地址

| 功能 | 现用地址 | 接入说明 |
| --- | --- | --- |
| 公共网关 | [ethna.me](https://ethna.me/)、`<名称>.ethna.me` | 单级 ENS 名称可通过对应子域访问。原生 IPNS 和多级 ENS 可走 `/ipns/<名称>/` |
| DNSLink 解析 | `dns.ethna.me/dns-query` | 供 Kubo 等客户端查询 ENS 网站记录 |
| KinPin 管理 | [kinpin.eachroot.com](https://kinpin.eachroot.com/console) | 开通站点、登录、同步和管理 API。原管理地址 `pin.ethna.me` 仍兼容已有客户端，IPFS 直连地址保持不变 |
| KinPin 托管 | `<slug>--pin.ethna.me`、`<slug>--<快照编号>--pin.ethna.me` | 分别访问当前已核验版本和指定快照，`slug` 是托管站点名 |
| KinTalk-kit 网页评论 | [接入指南](https://kintalk.eachroot.org/zh/#guide)、`https://comments.ethna.me/v1/comments.js` | 第三方静态网站可直接引入脚本。KinPage 在启用插件并为站点开放评论后，发布时自动打包本地脚本 |
| KinTalk 评论中继 | `wss://comments.ethna.me/` | 浏览器直接连接，收发留言和回复 |
| KinLink 设备中继 | `kinlink.eachroot.com` | 已配对的设备保留原地址，包括 `remote.ethna.me`、`connect.ethna.me` 和自建中继 |

发布产品官网时保留服务地址，避免旧文章失去评论、已安装的客户端无法同步，或已配对的设备需要重新连接。更新产品名称也无需改变已发布文章的讨论标识。

## 七个项目如何配合

下图展示一条从手机交稿到读者留言的路径。站主也可以直接在桌面写作。虚线表示可选的托管、部署或归档路径。

```mermaid
flowchart TB
    Mobile["邻页 Android"] -->|确认交稿| Remote["KinLink · 设备中继"]
    Remote -->|转交在线桌面| Desk["KinPage Windows · 写作与发布"]
    Desk -->|发布静态站点| Site["IPFS 版本与 IPNS 名称"]
    Site -->|解析并读取| Gateway["自选 IPFS 网关，如 Ethna"]
    Site -.->|固定并核验| Pin["KinPin · 在线快照"]
    Pin -.->|Ethna 可读取匹配的快照| Gateway
    Gateway --> Page["读者浏览器 · HTTPS 文章页"]
    Pin -.->|托管网址| Page
    Desk -.->|部署| Web["Cloudflare Pages 或 SSH 站点"]
    Web -.-> Page
    Page -->|启用评论时加载| Widget["KinTalk-kit · 网页组件"]
    Widget <-->|签名留言与实时回复| Relay["KinTalk · 评论中继"]
    Relay -.->|站主同步并选择归档| Desk
```

## 一篇文章从草稿到回复

### 1. 在手机上写，在桌面上发布

假设你在途中写了《周末手记》。没有网络也可以编辑 Markdown 草稿、添加配图或阅读之前缓存的文章。手机和桌面各自保存本机内容，只有确认发布后，手机才提交这篇稿件。

1. 在 Windows 的「设置 → 更多设置 → 插件」启用「手机远程」，打开插件设置，连接中继并生成配对二维码。在 Android 的「设置 → 桌面连接 → 配对桌面」扫码。
2. 手机上选择桌面和目标站点，确认发布。手机通过 HTTPS 联系二维码中的中继（默认 `kinlink.eachroot.com`），桌面主动建立 WSS 连接。中继在内存中转发请求，不持久保存稿件或任务。转发服务会接触请求内容，应选用可信的中继。
3. 桌面离线时可选「桌面上线后发布」，手机保留待交稿件并安排重试。桌面受理后，任务进入两端可查的[共享发布队列](../windows/docs/mobile-publish-tasks.md)。回执丢失可按原操作 ID 找回任务。

手机不用运行 IPFS 节点。生成站点、使用发布密钥、调用 Kubo 和核对托管结果都由 Windows 完成。直接在桌面写稿可以跳过配对。已有可信 HTTPS 入口的部署也可以用[本地 API 手动连接](../windows/docs/mobile-publish-tasks.md#手动连接)，扫码配对无需开启该监听。

### 2. 给文章一个关机后仍可打开的网址

桌面将文章、图片和样式生成静态站点。使用 IPFS 发布时，**CID** 标识这一版文件，**IPNS** 给不断更新的站点一个稳定名称。可选的 **ENS** 让读者用 `puremix.eth` 这样的名称找到对应内容。

| 你想做什么 | 具体做法 | 怎样判断成功 |
| --- | --- | --- |
| 让读者用浏览器访问 | 在 [ethna.me](https://ethna.me/) 输入名称。单级 ENS 可分享 [puremix.ethna.me](https://puremix.ethna.me/)，原生 IPNS 和多级 ENS 可走 `/ipns/<名称>/` 路径 | 在浏览器打开文章并检查图片和样式。网关缓存可能被回收 |
| 让在线节点保留整站 | 在 [KinPin 开通页](https://kinpin.eachroot.com/activate) 登记 ENS 或 IPNS 来源，把站点令牌填入「站点设置 → 外部服务」 | 查看发布任务或 [KinPin 工作台](https://kinpin.eachroot.com/console)，确认已核验快照的根 CID **等于本次发布的 CID** |
| 沿用单级 ENS 的网关网址 | 在 KinPin 开启「通过公共网关提供已核验版本」，保持 ENS 内容记录指向同一来源 | 有匹配快照时网关优先使用它。否则按当前名称记录解析。原生 IPNS 也可直接分享 KinPin 的托管网址 |
| 使用现有网站空间 | 把生成的站点部署到 Cloudflare Pages 或通过 SSH/rsync 上传到自己的服务器 | 打开目标站点的 HTTPS 文章地址。此路径可独立于 KinPin 和 Ethna 使用 |

[DNSLink 解析器](https://dns.ethna.me/dns-query?name=_dnslink.puremix.eth&type=TXT) 属于 Ethna 网关项目。它把 ENS 的内容记录转换成 Kubo 可查询的 DNSLink 记录。通过 IPNS 名称访问时，除了要有在线节点提供文件，还要保持 IPNS 记录有效。

KinPin 递归固定站点，核验数据块和首页，核验通过才切换托管版本。**收到同步回执时，线上仍可能是上一版。** 如果用本机作为唯一内容来源，请等本次核验完成再关机。

### 3. 读者直接在文章页留言

在「设置 → 更多设置 → 插件」启用「Nostr 评论」，为目标站点选择内置模板，例如 Notebook。在「站点设置 → Nostr 评论」勾选「在发布的网站上开放评论」，保存并重新发布。没有 IPNS 的站点要填写固定的 HTTPS 评论标识根地址。

- **打开文章**时，浏览器加载随站点发布的 `kinpage-plugins/nostr-comments/comments.js`。KinPage 自动把脚本放在文章页的 `body` 末尾，无需手工添加。
- **参与讨论**时，组件默认连接 `wss://comments.ethna.me/`。阅读公开讨论无需签名。留言和回复由读者用 NIP-07 签名器确认，浏览器将签名事件直接交给中继。中继基于 strfry 和 Go 写入策略运行。
- **保留讨论**时，站主可以在桌面同步、批准归档或隐藏评论，再次发布。批准的内容随 HTML 一起提供，中继暂时不可达时仍可阅读这些归档。隐藏只改变本站的展示，已公开的事件可能仍在其他副本中。

KinLink 设备中继 只转发给在线桌面。KinTalk 评论中继 会保存公开事件。关闭桌面会暂停新的交稿受理，已经发布的网页仍可以连接评论中继。更换域名时保留原文章讨论标识，更换中继时另行迁移历史。详见[评论接入与归档](../windows/docs/decentralized-comments.md)。

## 给已有静态网站加评论

在 HTTPS 文章模板的正文后放入一行，每页一次。可以先看[接入示例](https://kintalk.eachroot.org/zh/#demo)。

```html
<script src="https://comments.ethna.me/v1/comments.js" defer></script>
```

这条路径只用到网页组件和兼容的 Nostr 中继。站点可自托管脚本，用 `data-relay` 指向自建中继。默认按文章规范网址区分讨论，仅靠查询参数区分文章的网站应为每篇提供独立的 canonical 或明确的 `data-topic`。KinPage 生成的评论页已有本地脚本，请勿重复引入。

## 桌面插件与相关项目

- **内置插件**与桌面一同安装。灵感收集箱可从随手记或链接创建站点草稿。「发布任务」始终启用。「本地 API」「手机远程」「Nostr 评论」可单独配置。第三方插件包安装与外部运行时仍属[应用插件设计](../windows/docs/application-plugin-system.md)范围。
- **其他集成**按需选用。Pinnable、Filebase 提供其他固定方式，Telegram 和 X 用于文章同步，Plausible 用于访问统计。详见 [Windows 使用指南](../windows/README.md)。
- **[Planet](https://github.com/Planetable/Planet)** 是 macOS 上游项目。邻页保留部分模板并支持 `.planet` 备份导入导出。[PureKit](https://github.com/puremixlab/purekit) 是同样基于 MyGo 的 Go 界面组件库。两者都无需随邻页安装。

维护评论组件时，从 [KinTalk-kit](https://github.com/eachroot/kintalk-kit) 构建 `dist/comments.js`，同步到 KinPage 的 [web/comments.js](../windows/internal/nostrcomments/web/comments.js) 与KinTalk 仓库的 [deploy/v1/comments.js](https://github.com/eachroot/kintalk/blob/main/deploy/v1/comments.js)，并核对三份 SHA-256。已发布站点要重新发布才能更新本地副本。

## 开源组织与后续方向

七个项目已迁入 [EachRoot GitHub 组织](https://github.com/eachroot)。设备中继、评论服务与网页组件的仓库分别为 `kinlink`、`kintalk` 和 `kintalk-kit`。各项目的源码入口见[产品命名与项目分工](#产品命名与项目分工)。迁移只涉及代码托管，已发布的网站、评论脚本和设备配对继续使用[现有服务地址](#现有服务地址)。

如果本地已有克隆，先用 `git remote -v` 确认 `origin` 指向原官方仓库。以 KinPage 为例，按原有连接方式选择一条命令即可，无需重新克隆。使用个人 fork 的贡献者可更新指向官方仓库的 `upstream`，保留自己的 `origin`。

| 连接方式 | 更新 KinPage 官方仓库地址 |
| --- | --- |
| HTTPS | `git remote set-url origin https://github.com/eachroot/kinpage.git` |
| SSH | `git remote set-url origin git@github.com:eachroot/kinpage.git` |

其他六个项目将命令中的 `kinpage.git` 换成对应仓库名加 `.git`。完成后可用 `git ls-remote origin refs/heads/main` 核对远程主分支。官网、文档、插件和主题可根据需要在组织下另建仓库。

未来还可以围绕个人空间探索自主数字身份（Identity）、个人数据空间（Vault）、社交网络（Network）和个人 AI 助手（Agent）。这些方向尚未作为独立产品推出。
