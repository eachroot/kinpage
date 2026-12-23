<div align="center">
  <a href="https://kinpage.eachroot.org/zh/">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="docs/branding/kinpage-horizontal-reversed.svg">
      <img src="docs/branding/kinpage-horizontal-color.svg" alt="KinPage · Windows 版邻页" width="310">
    </picture>
  </a>
  <p>
    <a href="https://github.com/eachroot/kinpage/releases/latest"><img src="https://img.shields.io/github/v/release/eachroot/kinpage?label=release&amp;color=4f6b5b" alt="最新正式版"></a>
    <a href="https://github.com/eachroot/kinpage/actions/workflows/windows-ci.yml"><img src="https://github.com/eachroot/kinpage/actions/workflows/windows-ci.yml/badge.svg" alt="Windows Checks"></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-4f6b5b" alt="MIT"></a>
  </p>
  <p><a href="README.md">English</a> · <strong>简体中文</strong> · <a href="https://kinpage.eachroot.org/zh/">官网</a> · <a href="https://docs.eachroot.org/zh/">文档</a> · <a href="#从源码运行">从源码运行</a></p>
  <h1>独立写作，自由订阅。</h1>
  <p>在 Windows 上用 Markdown 写作，把个人网站发布到 IPFS 或自己的服务器，也可以离线阅读订阅的文章。</p>
  <p>
    <a href="https://apps.microsoft.com/detail/9NJ4SKP15ZSD?hl=zh-cn&amp;gl=CN&amp;mode=direct">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="https://get.microsoft.com/images/zh-cn%20light.svg">
        <img src="https://get.microsoft.com/images/zh-cn%20dark.svg" alt="从 Microsoft 获取邻页" height="40">
      </picture>
    </a>
    &nbsp;
    <a href="https://awesomemygo.dev/apps/planet-windows"><img src="https://awesomemygo.dev/badge.svg" alt="已收录于 Awesome MyGo" width="286" height="40"></a>
  </p>
  <p>
    <strong><a href="https://github.com/eachroot/kinpage/releases/latest">独立安装包</a></strong> ·
    <strong><a href="https://docs.eachroot.org/zh/start/first-site.html">发布第一篇文章 →</a></strong>
  </p>
</div>

**Windows x64。** Microsoft Store 提供经过签名的更新包。当前 GitHub 独立安装包和 MSIX 均未签名，请先[校验下载文件](#安装与更新)。

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/workspace-dashboard-dark.png">
    <img src="docs/screenshots/workspace-dashboard.png" alt="邻页写作台，左侧是站点列表，右侧显示最近的草稿和文章" width="900">
  </picture>
</p>

## 快速上手

邻页是 [EachRoot（森邻）](https://github.com/eachroot) 的 Windows 应用。安装后，电脑联网就能发布第一篇文章。手机、域名和托管服务都可以以后再加。

1. **创建站点。** 在侧栏「我的站点」旁点 **+**，填入希望读者看到的站点名称，选一套内置模板。
2. **保存草稿。** 选中站点，按 `Ctrl+N`，输入标题和一段正文。点「保存草稿」，再从写作台打开。草稿保存在这台电脑上。
3. **发布站点。** 先核对站点、正文和附件。点「发布」会更新整个站点。公开到 IPFS 的副本在修改或删除文章后仍可能存在。保持邻页运行，在「发布任务」里等 IPFS 发布和 IPNS 更新都完成。
4. **检查读者能否访问。** 复制发布后的 HTTPS 网址，在手机上切换到移动网络，再打开文章。含 `localhost` 或 `127.0.0.1` 的预览地址只能在本机使用。希望关机后仍能访问，请先[保留另一份在线副本](https://docs.eachroot.org/zh/start/offline.html)。

**只想读文章？** 在侧栏「关注」旁点 **+**，粘贴网站首页、订阅源链接、IPNS 名称或 `.eth` 地址，点「关注」，到「未读」里打开一篇文章。无需建站就可以[保存订阅以便离线阅读](https://docs.eachroot.org/zh/kinpage/read.html)。

## 安装与更新

已安装的用户请沿用原来的更新渠道。升级独立版前，先备份资料库并退出邻页。

| 渠道 | 如何安装 |
| --- | --- |
| [Microsoft Store](https://apps.microsoft.com/detail/9NJ4SKP15ZSD) | 在商店中安装或更新。商店版与 GitHub 独立版分别发布，版本号可能不同。 |
| [GitHub Releases](https://github.com/eachroot/kinpage/releases/latest) | 在同一发行页下载 `kinpage-safe-setup-…-amd64.exe` 和 `SHA256SUMS.txt`。校验后再运行安装器。升级时保留原安装目录。 |

<details>
<summary>用 PowerShell 校验独立安装包</summary>

在下载目录打开 PowerShell，把 `VERSION` 替换为下载文件名中的实际版本号。

```powershell
Get-FileHash -Algorithm SHA256 -LiteralPath .\kinpage-safe-setup-VERSION-amd64.exe
```

与 `SHA256SUMS.txt` 里同名文件的校验值逐位比对。不一致就停止安装。校验值相符只能说明文件与发布清单一致，无法验证发布者签名。请保持 Windows 安全防护开启。

[备份站点](https://docs.eachroot.org/zh/kinpage/backup.html) · [升级与恢复](windows/docs/safe-upgrade.md)

</details>

## 从写稿到读者访问

| 想做什么 | 从哪里开始 |
| --- | --- |
| 在 Android 上写稿 | 用[邻页移动端](https://github.com/eachroot/kinpage-mobile/blob/main/README.zh-CN.md)离线写稿。[通过 KinLink（邻通）配对](https://docs.eachroot.org/zh/kinlink/pair.html)后，手机确认交稿，电脑负责发布，两端都能查看同一条任务。 |
| 让网站持续在线 | [KinPin（邻存）](https://kinpin.eachroot.org/zh/) 跟踪 ENS 或 IPNS 名称并核验每个版本。关机前先[核对站点根 CID](https://docs.eachroot.org/zh/kinpin/verify.html)。 |
| 分享方便记忆的网址 | [Ethna Gateway](https://ethna.me/) 让读者用 HTTPS 访问 ENS 和 IPNS 网站。例如，`puremix.eth` 对应 [puremix.ethna.me](https://puremix.ethna.me/)。 |
| 邀请读者留言 | [启用 KinTalk（邻语）](https://docs.eachroot.org/zh/kintalk/kinpage.html)后重新发布，邻页会随站点发布评论组件。已有独立静态网站可[直接嵌入 KinTalk-kit](https://docs.eachroot.org/zh/kintalk/embed.html)。 |

<details>
<summary>域名解析、托管核验与旧版兼容</summary>

- 在 KinPin [登记站点](https://kinpin.eachroot.com/activate)，再到[工作台](https://kinpin.eachroot.com/console)领取站点令牌。新副本完整下载并通过核验后，托管网址才切换到新版本。同步期间读者仍可打开上一版。每份快照都有独立网址。启用「通过公共网关提供已核验版本」时，域名需要继续指向同一来源。
- Ethna 也支持[路径形式的网址](https://ethna.me/ipns/puremix.eth/)和 `/ipns/` 下的原生 IPNS 名称。[Ethna DNS](https://github.com/eachroot/ethna-gateway) 将 ENS 网站记录转换为 DNSLink 记录。
- 使用独立版 v0.2.0 时，手动填写托管地址 `https://kinpin.eachroot.com` 和设备中继地址 `https://kinlink.eachroot.com`。切换中继前先核对待交稿件和任务回执，再用电脑生成的新码重新配对。详见[现有服务地址与域名规划](docs/kinpage-ecosystem.md#现有服务地址)。

</details>

## 界面预览

<table>
  <tr>
    <td width="50%" align="center">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/writing-editor-dark.png">
        <img src="docs/screenshots/writing-editor.png" alt="编写和预览 Markdown" width="100%">
      </picture>
      <br>
      <sub>编写和预览 Markdown</sub>
    </td>
    <td width="50%" align="center">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/subscription-reader-dark.png">
        <img src="docs/screenshots/subscription-reader.png" alt="阅读订阅文章" width="100%">
      </picture>
      <br>
      <sub>阅读订阅文章</sub>
    </td>
  </tr>
</table>

<details>
<summary>查看附件、设置、写作徽章和年度回顾</summary>

<table>
  <tr>
    <td width="50%" align="center">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/writing-metadata-dark.png">
        <img src="docs/screenshots/writing-metadata.png" alt="管理标签与附件" width="100%">
      </picture>
      <br>
      <sub>管理标签与附件</sub>
    </td>
    <td width="50%" align="center">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/settings-dark.png">
        <img src="docs/screenshots/settings.png" alt="切换界面语言和网关" width="100%">
      </picture>
      <br>
      <sub>切换界面语言和网关</sub>
    </td>
  </tr>
  <tr>
    <td width="50%" align="center">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/writing-achievements-dark.png">
        <img src="docs/screenshots/writing-achievements.png" alt="查看写作徽章" width="100%">
      </picture>
      <br>
      <sub>查看写作徽章</sub>
    </td>
    <td width="50%" align="center">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/year-review-dark.png">
        <img src="docs/screenshots/year-review.png" alt="回顾这一年的写作记录" width="100%">
      </picture>
      <br>
      <sub>回顾这一年的写作记录</sub>
    </td>
  </tr>
</table>

</details>

## 核心特性

- **写作。** 把灵感收集箱里的素材变成草稿，预览 Markdown，添加配图和附件，用标签整理文章，也可以自定义文章网址。[写作指南](https://docs.eachroot.org/zh/kinpage/write.html)
- **阅读。** 关注 RSS、Atom、JSON Feed 和 IPFS 站点。搜索已保存的文章，听语音朗读，或在出发前把媒体保存到本机。[阅读指南](https://docs.eachroot.org/zh/kinpage/read.html)
- **保留自己的副本。** 选择站点模板，导出静态 HTML，迁移整个资料库，或将单个站点备份为 `.planet` 文件。[备份指南](https://docs.eachroot.org/zh/kinpage/backup.html)

<details>
<summary>快捷键、发布方式与扩展功能</summary>

| 快捷键 | 操作 |
| --- | --- |
| `Ctrl+N` · `Ctrl+D` · `Ctrl+E` | 新建文章 · 快捷发文 · 编辑选中的文章 |
| `Ctrl+F` · `Ctrl+O` · `Ctrl+,` | 切换列表搜索 · 打开 IPFS 资源 · 打开设置 |

在左侧工具栏底部的「设置」中切换简体中文、繁体中文和英文。「IPFS」面板可以查看节点状态与流量。

- **写作台。** 用 14 周热力图、写作徽章和本地年度回顾查看写作记录。支持 `flowchart` 和 `mermaid` 流程图、拖放附件和浮动目录。你可以在站点之间移动文章，以 `.article.zip` 格式导入或导出单篇文章，也可以生成 `podcast.xml`。
- **阅读器。** 用「今天」「未读」「收藏」和六种星标整理文章。支持关键词与语义混合检索、交互式清单、语音朗读，也能在沙箱里查看原始网页。
- **发布。** 内置 [Kubo](https://github.com/ipfs/kubo) 节点将站点发布到 IPFS，并在邻页运行期间续期 IPNS 记录。可以绑定 ENS 名称、切换网关，也能通过 Cloudflare Pages 或 SSH/rsync 部署。另支持 Pinnable 和 Filebase。
- **工具与插件。** 可用本地 API（`/v0/id`）、静态预览（`/public/*`）和本地网页客户端（`/app/`），也支持[应用插件](https://docs.eachroot.org/zh/kinpage/plugins.html)、Farcaster、创作者打赏、Plausible 统计、Telegram 与 X 同步。

</details>

## 从源码运行

准备 Windows x64、Git、与 [windows/go.mod](windows/go.mod) 匹配的 [Go](https://go.dev/dl/)、[Bun](https://bun.sh/) 和 WebView2 Runtime。制作独立安装包时还需要 [7-Zip](https://www.7-zip.org/)。

```powershell
git clone https://github.com/eachroot/kinpage.git
Set-Location kinpage/windows
bun install --frozen-lockfile
powershell -NoProfile -File scripts/prepare-kubo.ps1
bun run dev
```

<details>
<summary>开发检查与打包命令</summary>

以下命令都在 `windows/` 目录执行。

| 命令 | 用途 |
| --- | --- |
| `bun run dev` | 启动桌面应用开发环境。 |
| `bun run check:docs` | 仅修改[文档白名单内的文件](docs/git-workflow.md#纯文档检查)时执行，只需 Git 和 Bun。 |
| `bun run check` | 运行代码变更的完整检查，包括文档、格式、静态分析、测试和前端构建。 |
| `bun run security:check` | 联网检查依赖漏洞。 |
| `bun run build:exe` | 构建 `KinPage.exe` 和运行资源，输出到 `windows/build/exe/windows-amd64/`。 |
| `bun run build` | 先关闭邻页和 Kubo，再构建应用与安装包，输出到 `windows/build/windows-amd64/`。 |

Windows 应用使用 Go、[MyGo](https://github.com/egoist/mygo) 和 WebView2。[贡献指南](CONTRIBUTING.md) · [Git 协作](docs/git-workflow.md) · [发布流程](docs/releasing.md)

</details>

## 文档与支持

[使用文档](https://docs.eachroot.org/zh/) · [Windows 完整指南](windows/README.md) · [故障排查](https://docs.eachroot.org/zh/help/troubleshooting.html) · [更新日志](CHANGELOG.md) · [反馈问题](https://github.com/eachroot/kinpage/issues) · [安全政策](SECURITY.md) · [隐私政策](PRIVACY.md)

邻页是基于 macOS 上的 [Planetable/Planet](https://github.com/Planetable/Planet) 独立开发的 Windows 应用，采用 [MIT 许可证](LICENSE)，保留原版 Planet 版权声明。另见[第三方组件声明](NOTICE.md)、[品牌素材](docs/branding/README.md)和 [Awesome MyGo 收录页](https://awesomemygo.dev/apps/planet-windows)。

## Star 历史

<p align="center">
  <a href="https://www.star-history.com/?repos=eachroot%2Fkinpage&amp;type=date&amp;legend=top-left">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=eachroot/kinpage&amp;type=date&amp;legend=top-left&amp;theme=dark">
      <img src="https://api.star-history.com/chart?repos=eachroot/kinpage&amp;type=date&amp;legend=top-left" alt="KinPage 在 GitHub 上的 Star 数量变化">
    </picture>
  </a>
</p>
