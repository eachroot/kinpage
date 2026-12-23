<div align="center">
  <a href="https://kinpage.eachroot.org/">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="docs/branding/kinpage-horizontal-reversed.svg">
      <img src="docs/branding/kinpage-horizontal-color.svg" alt="KinPage for Windows" width="310">
    </picture>
  </a>
  <p>
    <a href="https://github.com/eachroot/kinpage/releases/latest"><img src="https://img.shields.io/github/v/release/eachroot/kinpage?label=release&amp;color=4f6b5b" alt="Latest stable release"></a>
    <a href="https://github.com/eachroot/kinpage/actions/workflows/windows-ci.yml"><img src="https://github.com/eachroot/kinpage/actions/workflows/windows-ci.yml/badge.svg" alt="Windows Checks"></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-4f6b5b" alt="MIT"></a>
  </p>
  <p><strong>English</strong> · <a href="README_zh.md">简体中文</a> · <a href="https://kinpage.eachroot.org/">Website</a> · <a href="https://docs.eachroot.org/">Docs</a> · <a href="#build-from-source">Build from source</a></p>
  <h1>Write your site. Follow the open web.</h1>
  <p>Write in Markdown on Windows, publish a personal site to IPFS or your own server, and read feeds offline.</p>
  <p>
    <a href="https://apps.microsoft.com/detail/9NJ4SKP15ZSD?mode=direct">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="https://get.microsoft.com/images/en-us%20light.svg">
        <img src="https://get.microsoft.com/images/en-us%20dark.svg" alt="Get KinPage from Microsoft" height="40">
      </picture>
    </a>
    &nbsp;
    <a href="https://awesomemygo.dev/apps/planet-windows"><img src="https://awesomemygo.dev/badge.svg" alt="Listed on Awesome MyGo" width="286" height="40"></a>
  </p>
  <p>
    <strong><a href="https://github.com/eachroot/kinpage/releases/latest">Standalone installer</a></strong> ·
    <strong><a href="https://docs.eachroot.org/start/first-site.html">Publish your first post →</a></strong>
  </p>
</div>

**Windows x64.** The Microsoft Store provides signed updates. The current GitHub installer and MSIX are unsigned. [Check the download](#install-and-update) before running it.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/en/workspace-dashboard-dark.png">
    <img src="docs/screenshots/en/workspace-dashboard.png" alt="KinPage writing desk with sites, the latest draft and recent articles" width="900">
  </picture>
</p>

## Quick start

KinPage is the Windows app in [EachRoot](https://github.com/eachroot). You can publish a first post with just this app and an internet connection. A phone, a domain name and a hosting account are optional.

1. **Create a site.** Choose **+** next to **My Sites**, give the site a public name and select a built-in template.
2. **Write a draft.** Select the site and press `Ctrl+N`. Enter a title and a paragraph. Choose **Save Draft** and reopen it from the writing desk. The draft stays on this computer.
3. **Publish.** Check the site, article and attachments first. **Publish** queues an update of the entire site. Public copies on IPFS can outlive an edit or deletion. Keep KinPage open until **Publish Tasks** shows the IPFS publication and IPNS update have finished.
4. **Check the reader link.** Copy the published HTTPS address and open the article on a phone using mobile data. A preview at `localhost` or `127.0.0.1` only works on your computer. To keep the site available when you shut down, [arrange another online copy](https://docs.eachroot.org/start/offline.html).

**Just here to read?** Choose **+** next to **Following** and paste a website, feed URL, IPNS name or `.eth` address. Select **Follow** and open a story in **Unread**. [Save a feed for offline reading](https://docs.eachroot.org/kinpage/read.html) without creating a site.

## Install and update

Choose one channel and keep using it for updates. Back up your library and quit KinPage before upgrading a standalone installation.

| Channel | How to install |
| --- | --- |
| [Microsoft Store](https://apps.microsoft.com/detail/9NJ4SKP15ZSD) | Install or update from the Store. Its release schedule is independent of GitHub. |
| [GitHub Releases](https://github.com/eachroot/kinpage/releases/latest) | For a standalone installation, download `kinpage-safe-setup-…-amd64.exe` and `SHA256SUMS.txt` from the same release. Check the file before running it. Keep the existing installation directory when upgrading. |

<details>
<summary>Verify the standalone download in PowerShell</summary>

Open PowerShell in the download folder. Replace `VERSION` with the exact version in the downloaded filename.

```powershell
Get-FileHash -Algorithm SHA256 -LiteralPath .\kinpage-safe-setup-VERSION-amd64.exe
```

Compare the full hash with the entry for the same file in `SHA256SUMS.txt`. Stop if they differ. A matching hash checks the file against the release list. It cannot verify a publisher signature. Keep Windows security protections enabled.

[Back up a site](https://docs.eachroot.org/kinpage/backup.html) · [Upgrade and recovery notes in Chinese](windows/docs/safe-upgrade.md)

</details>

## Publishing ecosystem

| If you want to… | Start here |
| --- | --- |
| Send drafts from Android | [KinPage Mobile](https://github.com/eachroot/kinpage-mobile) works offline. [Pair with KinLink](https://docs.eachroot.org/kinlink/pair.html) to send a confirmed draft to Windows and follow the same publishing task on both devices. |
| Keep a copy online | [KinPin](https://kinpin.eachroot.org/) follows an ENS or IPNS name and verifies each version. [Check the root CID](https://docs.eachroot.org/kinpin/verify.html) before turning off your computer. |
| Share a readable address | [Ethna Gateway](https://ethna.me/) opens ENS and IPNS sites over HTTPS. An ENS name such as `puremix.eth` becomes [puremix.ethna.me](https://puremix.ethna.me/). |
| Let readers reply | [Enable KinTalk](https://docs.eachroot.org/kintalk/kinpage.html) and republish your site. KinPage includes the comment widget. For a separate static website, [embed KinTalk-kit](https://docs.eachroot.org/kintalk/embed.html). |

<details>
<summary>Domain names, verified hosting and older installations</summary>

- [Register a site](https://kinpin.eachroot.com/activate) and get a site token from the [KinPin console](https://kinpin.eachroot.com/console). KinPin keeps serving the previous snapshot until it verifies the complete new copy. Each snapshot has its own URL. If you enable **Serve verified releases via public gateway**, keep the name pointing at the same source.
- Ethna also accepts [path links](https://ethna.me/ipns/puremix.eth/) and raw IPNS names under `/ipns/`. [Ethna DNS](https://github.com/eachroot/ethna-gateway) converts an ENS content record into a DNSLink record.
- On standalone v0.2.0, set hosting to `https://kinpin.eachroot.com` and the device relay to `https://kinlink.eachroot.com`. Before changing relays, check pending tasks and receipts. Pair again using a new code from Windows. [Service addresses and domain plan in Chinese](docs/kinpage-ecosystem.md#现有服务地址).

</details>

## Screenshots

<table>
  <tr>
    <td width="50%" align="center">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/en/writing-editor-dark.png">
        <img src="docs/screenshots/en/writing-editor.png" alt="Write and preview Markdown" width="100%">
      </picture>
      <br>
      <sub>Write and preview Markdown</sub>
    </td>
    <td width="50%" align="center">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/en/subscription-reader-dark.png">
        <img src="docs/screenshots/en/subscription-reader.png" alt="Read subscriptions" width="100%">
      </picture>
      <br>
      <sub>Read subscriptions</sub>
    </td>
  </tr>
</table>

<details>
<summary>Attachments, settings, writing badges and the year in review</summary>

<table>
  <tr>
    <td width="50%" align="center">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/en/writing-metadata-dark.png">
        <img src="docs/screenshots/en/writing-metadata.png" alt="Manage tags and attachments" width="100%">
      </picture>
      <br>
      <sub>Manage tags and attachments</sub>
    </td>
    <td width="50%" align="center">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/en/settings-dark.png">
        <img src="docs/screenshots/en/settings.png" alt="Choose a language and gateway" width="100%">
      </picture>
      <br>
      <sub>Choose a language and gateway</sub>
    </td>
  </tr>
  <tr>
    <td width="50%" align="center">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/en/writing-achievements-dark.png">
        <img src="docs/screenshots/en/writing-achievements.png" alt="Explore writing badges" width="100%">
      </picture>
      <br>
      <sub>Explore writing badges</sub>
    </td>
    <td width="50%" align="center">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/en/year-review-dark.png">
        <img src="docs/screenshots/en/year-review.png" alt="Review your writing year locally" width="100%">
      </picture>
      <br>
      <sub>Review your writing year locally</sub>
    </td>
  </tr>
</table>

</details>

## Features

- **Write.** Turn an item in the Idea Inbox into a draft, preview Markdown, add photos and attachments, and organize posts with tags or custom URLs. [Writing guide](https://docs.eachroot.org/kinpage/write.html)
- **Read.** Follow RSS, Atom, JSON Feed and IPFS sites. Search saved stories, listen to an article or pin media before a trip. [Reading guide](https://docs.eachroot.org/kinpage/read.html)
- **Keep your own copy.** Choose a template, export static HTML, move your library or back up a site as a `.planet` archive. [Backup guide](https://docs.eachroot.org/kinpage/backup.html)

<details>
<summary>Keyboard shortcuts, publishing options and integrations</summary>

| Shortcut | Action |
| --- | --- |
| `Ctrl+N` · `Ctrl+D` · `Ctrl+E` | New article · Quick Post · Edit the selected article |
| `Ctrl+F` · `Ctrl+O` · `Ctrl+,` | Toggle list search · Open an IPFS resource · Open settings |

Use **Settings** at the bottom of the left toolbar to switch between English, Simplified Chinese and Traditional Chinese. The **IPFS** panel shows the node’s status and traffic.

- **Writing desk.** A 14-week heatmap, writing badges and a local year in review track your progress. The editor supports `flowchart` and `mermaid` diagrams, drag-and-drop attachments and a floating outline. Move articles between sites, exchange individual posts as `.article.zip` files and generate `podcast.xml`.
- **Reader.** Organize articles in **Today**, **Unread** and **Favorites**, with six star types. Try keyword and semantic search, checklists, text-to-speech and the sandboxed original page view.
- **Publishing.** The bundled [Kubo](https://github.com/ipfs/kubo) node publishes to IPFS and renews IPNS records while KinPage runs. Bind an ENS name, switch gateways, or deploy through Cloudflare Pages or SSH/rsync. Pinnable and Filebase are also supported.
- **Tools and plugins.** Use the local API (`/v0/id`), preview static files (`/public/*`) or open the local web client (`/app/`). Explore [plugins](https://docs.eachroot.org/kinpage/plugins.html), Farcaster, creator tipping, Plausible analytics, Telegram and X sync.

</details>

## Build from source

Use Windows x64, Git, [Go](https://go.dev/dl/) matching [windows/go.mod](windows/go.mod), [Bun](https://bun.sh/) and the WebView2 Runtime. Install [7-Zip](https://www.7-zip.org/) for installer packaging.

```powershell
git clone https://github.com/eachroot/kinpage.git
Set-Location kinpage/windows
bun install --frozen-lockfile
powershell -NoProfile -File scripts/prepare-kubo.ps1
bun run dev
```

<details>
<summary>Development checks and builds</summary>

Run these commands from `windows/`.

| Command | Purpose |
| --- | --- |
| `bun run dev` | Start the native desktop app in development mode. |
| `bun run check:docs` | Check [documentation-only changes](docs/git-workflow.md#纯文档检查) using Git and Bun. |
| `bun run check` | Run the shared checks for code changes, including docs, formatting, static analysis, tests and the frontend build. |
| `bun run security:check` | Audit dependencies. Requires network access. |
| `bun run build:exe` | Build `KinPage.exe` and resources in `windows/build/exe/windows-amd64/`. |
| `bun run build` | Close KinPage and Kubo first. Package the app and installer in `windows/build/windows-amd64/`. |

The Windows app uses Go, [MyGo](https://github.com/egoist/mygo) and WebView2. [Contribute](CONTRIBUTING.md) · [Git workflow](docs/git-workflow.md) · [Release process](docs/releasing.md)

</details>

## Documentation and support

[Guides](https://docs.eachroot.org/) · [Full Windows guide in Chinese](windows/README.md) · [Troubleshooting](https://docs.eachroot.org/help/troubleshooting.html) · [Changelog](CHANGELOG.md) · [Issues](https://github.com/eachroot/kinpage/issues) · [Security](SECURITY.md) · [Privacy](PRIVACY.md)

KinPage is an independent Windows app derived from [Planetable/Planet](https://github.com/Planetable/Planet) for macOS. It retains the original copyright notices under the [MIT license](LICENSE). See [third-party notices](NOTICE.md), [brand assets](docs/branding/README.md) and the [Awesome MyGo listing](https://awesomemygo.dev/apps/planet-windows).

## Star History

<p align="center">
  <a href="https://www.star-history.com/?repos=eachroot%2Fkinpage&amp;type=date&amp;legend=top-left">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=eachroot/kinpage&amp;type=date&amp;legend=top-left&amp;theme=dark">
      <img src="https://api.star-history.com/chart?repos=eachroot/kinpage&amp;type=date&amp;legend=top-left" alt="GitHub stars for KinPage over time">
    </picture>
  </a>
</p>
