# VTS 无面捕插件 · Go 版

用鼠标驱动 Live2D 模型的 VTube Studio 插件，Go + [MyGo](https://mygo.run) 原生 UI 重写版。

> 这是 `go/` 目录，与仓库根目录的 Python 实现并存。行为以 Python 实现为准（见 `../PROJECT-CARDS.md` 的 R4）。

## 快速开始

```powershell
# 一次性准备：工作区内便携 Go 工具链（不装系统 Go）
. \.toolchain\env.ps1

cd go
go build ./...                      # 编译
go test ./...                       # 测试（界面包需用 -c 后直接跑，见下）

.\run.ps1                           # 开界面（会连 VTS）
.\run.ps1 -Headless                 # 只跑引擎，不开窗口
.\build.ps1                         # 打便携版 exe（-Installer 额外打安装包）
```

打包产物（`go/build/windows-amd64/`）：

| 文件 | 用途 |
|---|---|
| `VTS 无面捕插件.exe` | 窗口程序（MyGo 打的，约 14.6 MB），双击即用 |
| `VTS-Mouse-Control-CLI.exe` | 控制台程序，跑 `--calibrate` / `--diag` 这类需要终端的命令 |

**为什么是两个 exe**：MyGo 打出来的是窗口子系统程序（windowsgui），命令行里看不到输出、读不到 stdin，所以交互式的标定向导需要单独的控制台程序。这与原 Python 版的 `VTS-Mouse-Control.exe` + `VTS-Mouse-Control-CLI.exe` 一致。

## 目录结构

| 路径 | 作用 | 对应 Python |
|---|---|---|
| `cmd/vtsmc` | 入口与命令行（`--gui` / `--headless` / `--page` / `--diag` / `--version`） | `main.py` 的 main、`gui.py` 的 run |
| `internal/config` | 配置模型、默认值、范围夹取、读写 | `default_config` / `sanitize` / `CONFIG_LIMITS` |
| `internal/state` | 引擎与界面共享状态、日志 | `class AppState` |
| `internal/params` | VTS 参数表与安全范围 | `PARAM_ORDER` / `PARAM_RANGES` / `PARAM_INFO` |
| `internal/catalog` | 25 条动作 / 情绪目录 | `ACTION_CATALOG` |
| `internal/motion` | MAGIC 曲线、缓动、手势、待机引擎 | `MotionBank` / `IdleEngine` / `gesture_pose` |
| `internal/engine` | 跟随控制器、姿态合成、主循环 | `FocusBias`…`build_pose` / `engine_loop` |
| `internal/input` | 光标采样、Raw Input、全屏/锁光标判定、输入路由 | `MouseTracker` / `RawMouseSource` / `InputRouter` |
| `internal/vts` | VTube Studio WebSocket 协议客户端 | `class VTSClient` + pyvts |
| `internal/ui` | MyGo 原生 UI 的 7 页控制面板 | `gui.py` + `webui/` |
| `internal/vtstest` | 假 VTS 服务器，用于无 VTS 的端到端测试 | 无（新增） |

## 数据与配置

与 Python 版**共用同一份配置**：

- 数据目录优先级：`VTS_PLUGIN_DATA_DIR` → 程序目录下的 `portable.flag`/`portable.txt` → `%LOCALAPPDATA%\VTS-Mouse-Control` → `~/.vts-mouse-control` → 程序目录 → `%TEMP%`
- 配置文件 `vts_config.json` 字段与 Python 版逐项一致，可直接互相读写
- 授权 token 缓存 `vts_token.txt`，首次连接需在 VTS 弹窗点「允许」（引擎会等 120 秒）

两个兼容性坑已处理并有回归测试（`internal/config/config_test.go`）：

1. Python 把整数字段写成 `1800.0`，Go 的 `encoding/json` 默认拒绝 —— 读入前会归一化
2. `ui.folded` 是「页面 → 区块序号 → bool」的两层结构，不是一维

## 界面设计

界面按 unslop 的方法重做过一轮，方向写在 `internal/ui/theme.go` 顶部：

- **产品**：给不露脸的主播与桌宠用户的桌面插件，用鼠标让 VTube Studio 的模型自然呼吸、眨眼、跟着视线动
- **性格**：克制、精确、有一点温度
- **世界**：深夜直播间的仪表与台灯 —— 暖石墨中性阶打底，只留一个铜橙色的亮点
- **时刻**：总览页的**姿态罗盘**，把最后一帧实际注入的三轴角度画成环 + 橙点（X/Y）+ 指针（Z）
- **签名**：所有读数右对齐、固定小数位、不换行，刷新时数字不跳动

令牌（`internal/ui/widgets.go`）：

| 项目 | 取值 |
|---|---|
| 间距 | 全部 4px 网格：组内 8、组间 12 到 16、页面 24、卡片内 20 |
| 字号 | 五档：12 元信息 / 13 正文 / 14 卡片标题 / 20 页标题 / 28 主数值 |
| 圆角 | 控件 8、卡片 14、面板 16、罗盘 84（半径） |
| 颜色 | 暖石墨中性阶 + 铜橙强调色，强调色只占屏幕 0.5% 左右 |
| 字体 | Microsoft YaHei UI（Windows 上为中文设计的 UI 字族），正文行高 1.6 |

改界面时请沿用这些令牌，不要在页面里写死字号、间距或颜色 —— `widgets.go` 里有一份扫描规范（`s.FontSize` / `s.Padding` / `s.Gap` 都用令牌）。

**已知限制**：MyGo 1.0.0-beta.12 没有按元素指定字体族的 API（字体是主题级的），所以数字没法真正用等宽字体；这里用固定宽度列 + 固定小数位来代替，刷新时仍然不会抖动。

## 验证方式

```powershell
. \.toolchain\env.ps1; cd go

go build ./... ; go vet ./...                 # 全通过
go test ./... -count=1                        # config/engine/motion/vts 全绿

# 界面包测试：沙箱里 go test 无法在临时目录建 .test.exe，改为编译后直接跑
go test -c ./internal/ui -o .gobuild\ui.test.exe
& .gobuild\ui.test.exe -test.v
```

端到端（无需真实 VTS）：`internal/engine/loop_test.go` 起假 VTS 服务器，验证连接 → 认证 → 60Hz 注入 → 参数范围 → 安全限幅。

## 安全限幅标定

```powershell
.\VTS-Mouse-Control-CLI.exe --calibrate   # 交互式向导：逐轴推正弦，回车保留 / 输数字改
```

或点界面里的「打开标定向导」（会另起一个控制台窗口，因为向导需要 stdin 交互）。
写回 `safe.*` 之前会自动备份成 `vts_config.backup-<时间戳>.json`。

## 已知差异 / 尚未移植

- CLI 子命令 `--list-params` / `--probe` / `--scope` 未移植（`--version`/`--diag`/`--headless`/`--gui`/`--calibrate` 可用）
- `selftest.py`（1298 行自检工具）未移植，Go 侧由各包的单元测试 + 假 VTS 端到端测试替代
- 单实例互斥（`APP_MUTEX_NAME`）未实现，重复启动会开两个窗口
- 注入帧率实测 57–58 fps（目标 60），主循环调度损耗待优化
- 全屏游戏（加速度模式）逻辑与 Python 逐行一致，但未在真实全屏游戏下验证过

## 许可与署名

MIT。Live2D 动作算法与 MAGIC 关键帧数据集改编自 [Project AIRI](https://github.com/moeru-ai/airi)，Copyright (c) 2024-PRESENT Neko Ayaka / Moeru AI Project AIRI Team，MIT License。完整声明见 `../THIRD_PARTY_NOTICES.md`。