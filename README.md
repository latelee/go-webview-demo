# GoWebView

> 一个 Go + HTML/JS 前后端不分离的最小 WebView 示例工程，可编译为 PC 二进制与 Android APK。
>
> A minimal Go + HTML/JS (non-separated front/back-end) WebView demo, buildable as PC binaries and an Android APK.

## 功能 / Features

- **后端 / Backend**：Gin 监听 `9001` 端口，使用 `fmt` 打印日志，尽量少依赖；通过 `gopsutil` 采集主机、系统名、内核名、硬件架构与 CPU 信息，并返回当前时间。
- **前端 / Frontend**：`data/static/index.html` 单页，居中「显示信息」按钮；点击后请求 `/api/info`，显示四行内容——第一行大字 `Hell World`，其余三行小字（版本号、系统信息、当前时间），全部由后端返回。
- **配置 / Config**：`config.yaml` 提供端口与静态目录，代码中内置同值默认值兜底。
- **Android**：极简 WebView 壳 + `gomobile bind` 内嵌 Go 服务，资源随 APK 打包。
- **CI / 工作流**：GitHub Actions 产出 1 个 APK（`arm64-v8a`）与 Windows / Linux `amd64` 两个 PC zip；打 `v*` tag 时发布 Release。
- **构建标志 / Build flag**：CI 通过 `auto_release` 文件注入 `server.AutoRelease`（以及 `BuildTime`、`Version`），以区分 CI 构建与本地构建。

## 接口 / API

`GET /api/info` 返回 JSON：

```json
{
  "line1": "Hell World",
  "line2": "0.0.1",
  "line3": "myhost | windows | 10.0.19043 Build 19043 | x86_64 | 11th Gen Intel(R) Core(TM) i5-1145G7 @ 2.60GHz",
  "line4": "2026-12-26 10:17:50"
}
```

`GET /` 返回 `data/static/index.html`。

## 目录结构 / Layout

```
.
├── .github/workflows/build.yml   # CI：Android APK + PC 二进制 + Release
├── config.yaml                   # 端口、静态目录
├── VERSION                       # 版本号
├── main.go                       # PC 入口
├── server/server.go              # Gin 服务、默认值、/api/info、系统信息
├── mobile/server.go              # gomobile bind 导出入口（Start/Stop/Port）
├── data/static/index.html        # 前端页面
├── mybuild.sh                    # 本地构建脚本（支持 auto_release 标志）
├── android/                      # Android WebView 壳工程
├── go.mod / go.sum / vendor/
└── README.md
```

## 本地运行 / Run locally

```bash
# 直接运行（需先安装 Go 1.24+）
go run -mod=vendor .

# 或使用构建脚本
sh mybuild.sh              # 使用 VERSION 文件内容，回车确认
sh mybuild.sh 1.2.3        # 指定版本，通过 -ldflags 注入 server.Version
```

默认访问 `http://127.0.0.1:9001/`。端口与静态目录可在 `config.yaml` 中修改。

## Android APK 构建 / Build APK

1. 将仓库推送到 GitHub，工作流会自动触发（`push` 到 `main`/`master`、手动触发、或打 `v*` tag）。
2. 在 Actions 页面下载 `gowebview-<版本>-android` 产物（debug 签名，`arm64-v8a`，可直接侧载安装）。
3. 打 `v*` tag 时会额外发布 GitHub Release，包含 APK 与 PC 压缩包。

CI 编译时会创建 `auto_release` 文件（`echo "CICD release" > auto_release`），供 `mybuild.sh` / `gomobile bind` 注入 `server.AutoRelease`。

# 效果图

## Windows

![image-20261226111135471](README/image-20261226111135471.png)

## Linux

![image-20261226111215307](README/image-20261226111215307.png)

## Android

![image-20261226111709458](README/image-20261226111709458.png)
