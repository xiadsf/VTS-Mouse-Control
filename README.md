<div align="center">

# VTS 无面捕插件 (VTS-Mouse-Control)

**无需摄像头与手机面捕，用鼠标就能让 VTube Studio 模型自然呼吸、眨眼、跟随视线与游戏互动**

[![Version](https://img.shields.io/badge/version-0.4.2-4f46e5.svg)](CHANGELOG.md)
[![License: MIT](https://img.shields.io/badge/license-MIT-22c55e.svg)](LICENSE)
[![Platform](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-0078d4.svg)](#安装与快速开始)
[![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8.svg)](https://go.dev/)
[![UI](https://img.shields.io/badge/UI-MyGo%20native-10b981.svg)](https://mygo.run)
[![VTube Studio](https://img.shields.io/badge/VTube%20Studio-Plugin-10b981.svg)](#安装与快速开始)

[核心特性](#核心功能特性) · [适用场景](#适用场景) · [安装与快速开始](#安装与快速开始) · [使用与设置导览](#使用与设置导览) · [数据与配置](#数据与配置) · [从源码构建](#从源码构建) · [已知限制](#已知限制) · [开源许可证](#开源许可证)

</div>

---

## 项目简介

**VTS 无面捕插件** 是一款面向 Windows 的轻量级 [VTube Studio](https://denchisoft.com/) 插件。无需摄像头、手机面捕或高算力识别软件，只需正常使用鼠标，就能让 Live2D 模型具备自然的转头、视线跟随、呼吸、眨眼与丰富微动作。

当前主发行版（v0.4.2）使用 **Go 1.27.5 + [MyGo](https://mygo.run) 原生 UI** 重写：桌面控制面板与驱动引擎都编译在同一个原生窗口程序里，**不再依赖 Python、Node.js 或 WebView2 运行时**。GitHub Release 提供 Windows x64 安装包。

仓库根目录同时保留了 Python 参考实现（`main.py` / `gui.py` / `webui/`）。Go 版在算法、配置语义与 VTS 协议行为上以 Python 实现为对照逐项移植，两者共用同一份配置与授权缓存文件。Go 版开发细节见 [go/README.md](go/README.md)。

### 它解决了什么问题？

- **不露脸、不开摄像头，模型也不再僵硬**：鼠标静止时不会停成一张静态立绘，呼吸、眨眼和随机微动作始终自然播放；移动鼠标时视线平滑接管，停手后柔和过渡回待机。
- **玩全屏游戏锁鼠标，模型依然会动**：FPS、3D 等全屏游戏时，光标通常会被锁定在屏幕中央导致普通鼠标追踪失效。本插件会自动感应全屏锁光标状态，并切换为基于 Raw Input 的相对位移模式，甩枪、转视角时模型都能同步响应。
- **开箱即用，告别手动改代码**：自带原生桌面设置窗口，所有开关和滑块实时生效、自动保存；针对不同模型还提供安全幅度限制和标定向导，避免脸部拉伸或误张嘴。

---

## 核心功能特性

- **自然平滑的叠加式跟随**
  - 待机呼吸、眨眼和微动作作为常驻底盘始终运行，鼠标移动时跟随效果平滑淡入，停止移动后自然淡出，告别生硬卡顿的切换感。
  - 跟随时自动收敛多余的头部晃动，让模型视线稳稳看向光标方向，同时保留自然的呼吸与身体律动。
- **全屏游戏自动接管**
  - 自动识别全屏游戏与光标锁定状态，平滑切换为基于鼠标移动速度和方向的跟随模式；可单独调节游戏内灵敏度、甩鼠响应与自动回中速度，退出游戏后自动切回桌面模式。
- **丰富的待机微动作与情绪**
  - 内置 25 条动作 / 情绪目录与多组自然待机曲线：眨眼、视线微扫、点头、摇头、歪头、环视、浅笑、打哈欠等，还可开启跟随节拍（BPM）的轻度律动。
  - 每项动作都可以独立开启或关闭、调整出现频率与时长，并支持点击一键预览效果。
- **模型自带表情联动与安全保护**
  - 情绪除内置参数驱动外，还支持直接触发当前模型自带的表情或 VTS 热键，表现更贴合原画效果。
  - 内置安全限幅保护与交互式标定向导，帮助不同风格的 Live2D 模型避免大幅仰头拉伸或误触张嘴；标定写回前自动备份配置。
- **轻量原生桌面控制面板**
  - 7 页控制面板：总览、鼠标跟随、待机动作、全屏游戏、基础设置、运行日志、关于；支持浅色 / 深色主题与高分屏自适应，所有修改即时生效并自动保存。
  - 界面使用 MyGo 纯 Go 绘制（暖石墨 + 铜橙主题），总览页提供实时「姿态罗盘」，画出最后一帧实际注入的三轴角度；启动更快，也不需要安装 WebView2。

---

## 适用场景

| 适用人群 | 常见场景 | 使用体验 |
| --- | --- | --- |
| **无面捕虚拟主播 / 轻度直播用户** | 不方便架设摄像头、注重隐私，或不想让手机面捕长时间发热耗电时的日常聊天、编程、学习直播 | 仅靠日常鼠标操作即可获得自然呼吸、眨眼与视线跟随，资源占用低 |
| **游戏主播 / 录屏创作者** | 游玩 FPS、TPS、动作类等会锁定光标的全屏游戏 | 自动接管游戏内鼠标移动，转动视角或快速甩鼠时模型同步做出反应 |
| **桌面陪伴 / 桌宠用户** | 将 VTube Studio 挂在屏幕角落作为桌面角色陪伴 | 即使长时间不动鼠标，模型也会自然呼吸、眨眼并随机做出可爱微动作 |

---

## 安装与快速开始

### 环境要求

- **操作系统**：Windows 10 / Windows 11（64 位 `x64`）
- **VTube Studio**：已安装并加载好 Live2D 模型
- **VTube Studio API**：在 VTS 中打开 **设置（齿轮图标）→ 常规设置 → VTube Studio Plugins → Start API**（默认监听 `127.0.0.1:8001`）
- **使用 Release 安装包**：无需安装 Python、Node.js 或 WebView2 运行时
- **从源码构建**：Go `1.27.5`（见 [从源码构建](#从源码构建)）

### 方式一：下载安装包（推荐）

1. 前往 [GitHub Releases](https://github.com/xiadsf/VTS-Mouse-Control/releases) 下载最新版 `vts-mouse-control-setup-0.4.2-amd64.exe`（推荐同时下载 `SHA256SUMS-installer.txt`）。
2. （可选）校验安装包 SHA256：

   ```powershell
   (Get-FileHash .\vts-mouse-control-setup-0.4.2-amd64.exe -Algorithm SHA256).Hash
   # 或：certutil -hashfile .\vts-mouse-control-setup-0.4.2-amd64.exe SHA256
   ```

   当前 v0.4.2 安装包的 SHA256 为：

   ```text
   c6b678c19b29fe1ec57ffb5dc58d52c25b462ec141c5c52eb2d1529947ad623a
   ```

3. 双击安装包并按向导完成安装（当前用户安装，无需管理员权限）：
   - 默认安装目录：`%LOCALAPPDATA%\Programs\VTS 无面捕插件`
   - 创建开始菜单快捷方式；完成页可选择创建桌面快捷方式
   - 在「Windows 设置 → 应用」中注册卸载程序，可随时卸载
4. 启动 **VTS 无面捕插件**，按下方步骤在 VTube Studio 中点击允许完成首次授权。

> **关于代码签名**：当前安装包**未使用商业代码签名证书**，Windows SmartScreen 可能提示「Windows 已保护你的电脑」。请先按上面命令核对 SHA256 与 `SHA256SUMS-installer.txt` 一致，再点击「更多信息 → 仍要运行」。

### 方式二：免安装运行（便携版）

从源码构建得到的 `go/build/windows-amd64/VTS 无面捕插件.exe` 与 `VTS-Mouse-Control-CLI.exe` 可放在任意目录直接运行，无需安装。若希望配置跟随程序目录存放，在程序同级目录新建空文件 `portable.flag` 或 `portable.txt` 即可（详见 [数据与配置](#数据与配置)）。构建方法见 [从源码构建](#从源码构建)。

### 首次连接授权

1. 保持 VTube Studio 运行并加载你的 Live2D 模型，确认 Start API 已开启（默认 `127.0.0.1:8001`）。
2. 启动 **VTS 无面捕插件**。
3. 第一次连接时，VTube Studio 会弹出本插件的授权提示，点击 **Allow（允许）** 即可立即生效（引擎最多等待约 120 秒）。
4. 授权凭证会自动保存到 `vts_token.txt`，之后再次启动无需重复确认。
5. 所有常用功能都可以在设置面板中实时调节，无需编辑任何配置文件。如果个别模型抬头幅度过大或容易误张嘴，可在「基础设置 → 模型安全限幅」调整或运行标定。

> **连接失败排查**：确认 VTS 的 Start API 已开启且端口与插件「基础设置」一致；在面板「运行日志」中查看报错；如果授权异常，关闭插件后删除 `vts_token.txt`，重启插件并重新点击 Allow。

---

## 使用与设置导览

本插件的所有参数均可在桌面界面中直接调节并自动保存，无需手动修改配置文件：

| 页面 | 你可以做什么 |
| --- | --- |
| **总览** | 查看 VTS 连接状态、实时帧率与当前动作，查看实时三轴「姿态罗盘」，一键启停驱动或切换常用开关 |
| **鼠标跟随** | 调整跟随灵敏度、平滑度、左右 / 上下转动幅度、轴向翻转、中心原点，以及进入 / 退出跟随的过渡速度 |
| **待机动作** | 切换待机节奏，开关 25 条动作 / 情绪、调整权重 / 频率 / 时长并一键试播，配置模型原生表情 / 热键联动与节拍律动 |
| **全屏游戏** | 选择自动识别或手动切换游戏模式，单独微调锁光标状态下的移动灵敏度、甩鼠加速与自动回中速度 |
| **基础设置** | 修改 VTS 连接地址与端口、引擎帧率、AIRI 微动作参数与模型安全限幅，以及启动标定向导 |
| **运行日志** | 查看引擎实时输出（最近 200 行），复制日志用于排查或反馈 |
| **关于** | 查看版本信息、项目背景、已连接模型与配置文件所在目录 |

### 命令行参数

窗口版与 `VTS-Mouse-Control-CLI.exe` 使用同一套参数（`--calibrate` 等需要终端交互的命令请使用 CLI 或 `go run`）：

| 参数 | 说明 |
| --- | --- |
| `--gui` | 打开桌面控制面板（默认行为） |
| `--page=<name>` | 启动后直接打开指定页面：`overview` / `follow` / `idle` / `game` / `settings` / `logs` / `about` |
| `--headless` | 只运行驱动引擎，不打开窗口 |
| `--diag` | 打印版本、数据目录、配置 / 令牌 / 日志路径、VTS 目标、引擎频率与动作数量后退出 |
| `--calibrate` | 进入安全限幅标定向导（交互式，需要终端与运行中的 VTS） |
| `--version` | 打印版本号后退出 |

### 安全限幅标定

如果发现模型仰头过大、歪头过度或莫名张嘴，可以运行交互式标定向导：

```powershell
cd go
go run ./cmd/vtsmc --calibrate
```

- 向导会独占 VTS 连接，逐轴推进正弦运动，按回车保留当前值，或输入数字修改后回车。
- 写回 `safe.*` 之前会自动备份为 `vts_config.backup-<时间戳>.json`。
- 当前 Release 的安装包**只包含桌面主程序**，未随身附带控制台版 `VTS-Mouse-Control-CLI.exe`；安装版的「打开标定向导」按钮需要同目录存在该 CLI 才能获得完整控制台输出。请使用上面的源码命令，或按 [从源码构建](#从源码构建) 生成 CLI 后放入同目录。

---

## 数据与配置

Go 版与 Python 版**共用同一份配置格式和同一个数据目录**，老用户升级不丢配置。数据目录按以下优先级解析（取第一个可写目录）：

1. 环境变量 `VTS_PLUGIN_DATA_DIR`
2. 程序目录（仅当程序目录下存在 `portable.flag` 或 `portable.txt` 时）
3. `%LOCALAPPDATA%\VTS-Mouse-Control`（默认）
4. `~/.vts-mouse-control`
5. 程序所在目录
6. `%TEMP%\VTS-Mouse-Control`

默认数据目录下的文件：

| 文件 | 用途 |
| --- | --- |
| `vts_config.json` | 全部界面设置，修改后自动保存；Go 版与 Python 版字段逐项一致 |
| `vts_token.txt` | VTube Studio 插件授权凭证；授权异常时删除后重启可重新弹窗授权 |
| `vts_engine.log` | 运行日志（反馈问题时可附上报错片段） |
| `vts_config.backup-<时间戳>.json` | 标定向导写回安全限幅前的自动备份 |

- 兼容性说明：Go 版能正确读取 Python 版写出的 `1800.0` 这类整数值浮点，以及两层结构的 `ui.folded`。
- 如需恢复默认设置，可在对应页面点击「重置本页」，或关闭程序后删除 / 重命名 `vts_config.json`。
- 实际路径可在界面 **关于** 页或 `--diag` 输出中查看。

---

## 从源码构建

### 环境准备

- Windows 10 / 11 x64
- Go **1.27.5**（`go version` 确认）
- 仅生成 NSIS 安装包时需要 NSIS 3.x：`go tool mygo build` 在 Windows 上找不到 NSIS 时会自动下载；也可自行安装 NSIS 并加入 `PATH`，或只用 `go\build.ps1`（不带 `-Installer`）构建窗口程序。

### 克隆与运行（Go 版，当前主实现）

```powershell
git clone https://github.com/xiadsf/VTS-Mouse-Control.git
cd VTS-Mouse-Control\go

go run ./cmd/vtsmc                 # 打开桌面控制面板
go run ./cmd/vtsmc --headless      # 只运行引擎
go run ./cmd/vtsmc --version       # 验证构建与版本号
```

`go\run.ps1` 与 `go\build.ps1` 会在存在 `.toolchain\env.ps1` 时自动加载工作区便携 Go 工具链；普通 clone 没有该目录时直接使用 `PATH` 中的 Go。

### 构建与打包

```powershell
cd go
go build ./...
go vet ./...
go test ./...

.\build.ps1                 # 窗口程序（不生成安装包，不需要 NSIS）
.\build.ps1 -Installer      # 窗口程序 + 控制台版 CLI + NSIS 安装包
```

产物位于 `go\build\windows-amd64\`：

| 文件 | 说明 |
| --- | --- |
| `VTS 无面捕插件.exe` | 桌面主程序（窗口子系统，双击即用） |
| `VTS-Mouse-Control-CLI.exe` | 控制台程序，用于 `--calibrate` / `--diag` 等需要终端的命令（由 `build.ps1` 构建） |
| `vts-mouse-control-setup-<version>-amd64.exe` | Windows x64 安装包（`-Installer` 时由 MyGo / NSIS 生成） |

> 界面包测试若在此环境无法直接 `go test`，可按 [go/README.md](go/README.md) 的方式先 `go test -c ./internal/ui -o .gobuild\ui.test.exe` 再运行。无真实 VTS 时，`internal/vtstest` 提供假 VTS 服务器用于端到端测试。

### Python 参考实现（仓库保留，非当前发行版）

```powershell
python -m venv .venv
.\.venv\Scripts\Activate.ps1
pip install -r requirements.txt
python gui.py                      # 或双击 run.bat / run.vbs
python main.py --headless
```

根目录的 `build.ps1`、`VTS-Mouse-Control.spec` 与 `requirements-build.txt` 对应 Python 版的 PyInstaller 打包流程；当前 GitHub Release 发布的是 Go 原生版安装包。

### GitHub Actions

推送到 `main`（仅文档改动除外）或在 Actions 页手动触发 `workflow_dispatch` 时，[.github/workflows/release.yml](.github/workflows/release.yml) 会在 `windows-latest` 上执行 `go vet` / `go build` / `go test`，构建安装包、控制台 CLI 与便携 ZIP，连同 `SHA256SUMS*.txt` 一起上传为 Actions Artifacts。正式 Release 由维护者核对产物后手动发布。

---

## 项目结构

```text
VTS-Mouse-Control/
├── go/                            # 当前主实现：Go + MyGo 原生桌面版
│   ├── cmd/vtsmc/                 # 入口与命令行（GUI / headless / diag / calibrate）
│   ├── internal/                  # engine / input / motion / vts / config / ui / vtstest ...
│   ├── resources/icon.png         # 桌面图标资源
│   ├── mygo.json                  # MyGo 应用配置（名称、版本、标识、输出目录）
│   ├── build.ps1 / run.ps1        # Windows 构建 / 开发运行脚本
│   ├── go.mod / go.sum
│   └── README.md                  # Go 版开发说明（设计、验证、已知差异）
├── main.py / gui.py / webui/      # Python 参考实现（pywebview 壳 + Web 前端）
├── airi_motions.json              # Python 版待机动作曲线数据（源自 Project AIRI）
├── airi_motions_var.json          # Python 版扩展随机待机动作曲线数据
├── selftest.py / magic_gen.py     # Python 离线自测与曲线扩样工具
├── build.ps1 / VTS-Mouse-Control.spec / requirements*.txt  # Python 旧版打包
├── version.py                     # Python 版版本与项目元信息
├── .github/workflows/release.yml  # GitHub Actions 自动构建与发布流水线
├── CHANGELOG.md                   # 版本更新日志
├── THIRD_PARTY_NOTICES.md         # 上游与第三方组件版权与许可声明
├── LICENSE                        # MIT 开源许可证
└── README.md                      # 本说明文档
```

---

## 已知限制

- 当前 Release 安装包只包含 Go 桌面主程序；`VTS-Mouse-Control-CLI.exe` 需通过源码构建或 `go run` 使用。
- Go 版尚未移植 Python 的调试子命令 `--list-params` / `--probe` / `--scope`；`--version` / `--diag` / `--headless` / `--gui` / `--page` / `--calibrate` 可用。
- 单实例互斥尚未在 Go 版实现，重复启动会打开多个窗口。
- 注入帧率实测约 57–58 fps（目标 60 Hz），主循环调度损耗仍待优化。
- 全屏游戏（加速度模式）逻辑与 Python 版逐行一致，但尚未在真实全屏游戏环境下验证。
- `selftest.py`（Python 自检工具）未移植到 Go；Go 侧由各包单元测试与假 VTS 服务器端到端测试替代。
- MyGo 1.0.0-beta.12 尚不支持按元素指定字体族，界面数字以固定宽度列与固定小数位代替等宽字体。
- 安装包未做代码签名，首次运行可能出现 SmartScreen 提示（请先核对 SHA256）。

---

## 反馈与贡献

欢迎通过 Issue 反馈使用问题、分享调参心得，或提交 Pull Request 一起改进本项目。

- **提交问题反馈（Issue）**：请简要描述复现步骤，并附上 Windows 版本、VTube Studio 版本、插件版本以及「运行日志」中的报错信息（注意隐藏个人路径或授权信息）。
- **参与代码贡献（PR）**：
  1. Fork 本仓库并新建分支（如 `git checkout -b feat/your-idea`）。
  2. Go 版改动后至少运行：

     ```powershell
     cd go
     go vet ./...
     go build ./...
     go test ./...
     ```

  3. 提交 Pull Request 并说明改动内容与在 VTube Studio 中的实际效果。请勿提交本机生成的 `vts_config.json`、`vts_token.txt`、日志文件或本地 VTS 模型导出配置。

---

## 开源许可证

本项目（**VTS-Mouse-Control**）基于 **[MIT License](LICENSE)** 开源发布（`Copyright (c) 2026 xiadsf`）。
你可以在遵守 MIT 许可证条款及保留原始版权声明的前提下，自由使用、复制、修改、合并、发布和分发本项目的源代码与构建产物。

所有上游项目及第三方组件的版权归属声明与许可证文本收录于 **[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)**，随源码一同提供。Go 版使用的主要开源组件包括：

- **[MyGo](https://github.com/egoist/mygo)** — 纯 Go 跨平台原生 UI 库（MIT License），用于桌面界面与 Windows 安装包构建。
- **[coder/websocket](https://github.com/coder/websocket)** — WebSocket 客户端（ISC License），用于 VTube Studio API 通信。
- **[golang.org/x/image](https://pkg.go.dev/golang.org/x/image)**、**[golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys)** — Go 官方扩展库（BSD 3-Clause License）。

---

## 原始项目署名与致谢

本项目在 Live2D 待机与视线控制算法、动作策略及曲线数据集上移植和改编自 **Project AIRI**，在此严格保留原项目的原始署名与版权归属声明：

- **[Project AIRI (`moeru-ai/airi`)](https://github.com/moeru-ai/airi)**
  - **原始版权声明**：`Copyright (c) 2024-PRESENT Neko Ayaka`（上游团队：Moeru AI Project AIRI Team）
  - **原项目许可证**：MIT License（完整原文见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)）
  - **移植与参考范围**：
    - `airi_motions.json`：提取自 AIRI (`@proj-airi/stage-ui-live2d` / `use-live2d-motion-magic`) 的内置 MAGIC 关键帧数据集；`airi_motions_var.json` 与 `magic_gen.py` 基于该数据集离线 VAR(2) 扩样生成。Go 版对应数据位于 `go/internal/motion/`。
    - `main.py`（Python 参考实现）与 `go/internal/engine`、`go/internal/motion` 中的自然视线分担（`focus-bias.ts`）、视线锁定思路（`view-target.ts`）、扫视非均匀间隔概率分布（`eye-motions.ts` / `gaze.ts`）、二阶弹簧跟随（`motion-control-spring.ts`）、节拍律动（`beat-sync.ts`）以及情绪/策略分组（`constants/emotions.ts`、`controls/policy.ts`）。

同时感谢以下开源项目与官方生态：

- **[VTube Studio](https://denchisoft.com/)** — 提供开放稳定的本地插件接口与参数驱动能力。
- **[pyvts](https://github.com/Genteki/pyvts)** — Python VTube Studio API 客户端库（MIT License），用于 Python 参考实现。
- **[pywebview](https://github.com/r0x0r/pywebview)** — 轻量级桌面窗口框架（BSD 3-Clause License），用于 Python 参考实现。
- **[Live2D Cubism](https://www.live2d.com/)** — 自然眨眼、呼吸与平滑过渡曲线的设计参考来源。
