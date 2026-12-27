# Music Tag

[![Release](https://img.shields.io/github/v/release/jqtmviyu/MusicTag)](https://github.com/jqtmviyu/MusicTag/releases)

Music Tag 是用 [MyGo](https://github.com/egoist/mygo) 原生 UI 重做的音频标签编辑器，对照原版 MusicTag 实现 macOS 版：批量读写音频标签、在线匹配歌曲信息与歌词、管理封面，界面为简体中文 / English 双语。

## 功能

- **标签读写**：标题、艺术家、专辑、专辑艺术家、年份、流派、音轨、碟号、作曲、作词、注释、歌词；只写改动过的字段，保存时保留文件修改时间，支持撤销上次保存、清空字段、简繁转换。
- **批量处理**：按模板或正则从文件名回填标签、按模板重命名并同步 .lrc / 封面、批量下载歌词与封面、批量提取 / 缩放封面。
- **在线匹配**：网易云、QQ 音乐、酷我、酷狗、iTunes、LRCLIB、咪咕、MusicBrainz；单曲与批量并发匹配，每个字段可单独设置覆盖或跳过。
- **歌词**：内置歌词编辑器，支持时间轴调整、去空行 / 标签 / 时间轴、导入导出 LRC、翻译合并、纯音乐跳过，保存标签时可同时写出 .lrc。
- **封面**：查看嵌入封面、导入本地图片、删除、导出、修改分辨率，支持覆盖开关与格式 / 大小校验。
- **界面**：文件表格虚拟化、自定义列、过滤排序、目录监控、拖放文件、目录管理、托盘图标、深浅色主题跟随系统。

完整的功能对照与限制说明见 [docs/FEATURES.md](docs/FEATURES.md)。

## 支持的格式

已实测读写：MP3、FLAC、M4A/MP4、AAC、OGG、Opus、WAV、AIFF、WMA、WavPack（.wv）。

APE、DSF/DFF、Musepack（.mpc）、TAK 依赖 TagLib 的 WASM 构建，未实测；文件可以正常读入列表，保存失败时会提示。

## 下载

从 [Releases](https://github.com/jqtmviyu/MusicTag/releases) 下载最新版本：

- **macOS**：`music-tag-<版本>.dmg`，通用二进制（Apple Silicon 与 Intel），要求 macOS 13 及以上。当前构建为 ad-hoc 签名，首次打开需在 Finder 中右键应用选择「打开」，或执行：
  ```sh
  xattr -dr com.apple.quarantine "/Applications/Music Tag.app"
  ```
- **Windows**：`music-tag-setup-<版本>-<架构>.exe` 安装包（amd64 / arm64）。
- **Linux**：`.deb`、`.rpm` 与 `.tar.gz`（amd64 / arm64）。

## 从源码运行

需要 Go 1.27.4 及以上，无需 cgo，也无需 Node.js / Bun。

```sh
# 开发模式运行，改动代码自动重建
go tool mygo dev

# 构建当前平台
go tool mygo build

# 构建 macOS 通用包，产物在 build/darwin-universal/
go tool mygo build -platform darwin/universal

# 构建其他平台
go tool mygo build -platform "windows/amd64,windows/arm64,linux/amd64,linux/arm64"
```

运行测试：

```sh
CGO_ENABLED=0 go test ./...
```

联网测试默认跳过，设置 `MTAG_LIVE=1` 后运行 `go test ./internal/source/...`。

## 发布

推送 `v` 开头的标签即触发 GitHub Actions 构建并发布 Release：

```sh
git tag v0.1.0
git push origin v0.1.0
```

工作流 `.github/workflows/release.yml` 会在 macOS runner 上构建通用 dmg，在 Ubuntu runner 上构建 Windows 安装包与 Linux 安装包，汇总后上传到对应标签的 Release，并附带 `SHA256SUMS`。版本号取自标签（去掉前导 `v`），无需修改 `mygo.json` 中的 `version`。

## 许可证

本项目采用 [MITNC-1.0（MIT + NO CLAUDE License）](LICENSE) 授权：保留 MIT 的全部权限，但排除 Anthropic, PBC 及其关联方、代理，以及 Claude、Claude Code 等由 Anthropic 运营或控制的模型与工具，授予非排除方的使用、修改与分发权利仅限非排除用途。

这是**源码可用（source-available）**许可，不属于 OSI 定义的开源许可。该许可约束的是被许可方的使用行为，无法在技术上阻止任何人访问公开仓库；如需彻底限制访问，请将仓库设为私有。第三方依赖保留各自许可证，主要包括 MyGo（MIT）与 go-taglib / TagLib（LGPL-2.1）。
