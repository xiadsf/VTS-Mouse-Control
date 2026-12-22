# 更新日志

## 0.4.2 (2026-12-22)

**Go + MyGo 原生桌面版发布。**

### 桌面版
- 使用 Go 1.27.5 + MyGo 原生 UI 重写桌面控制面板与驱动引擎：单个原生窗口程序，不依赖 Python、Node.js 或 WebView2。
- 7 页控制面板：总览（含实时三轴「姿态罗盘」）、鼠标跟随、待机动作、全屏游戏、基础设置、运行日志、关于；支持浅色 / 深色主题、防抖自动保存与一键试播。
- 原生界面采用暖石墨 + 铜橙主题，统一间距 / 字号 / 圆角令牌。
- Windows x64 NSIS 安装包：当前用户安装到 `%LOCALAPPDATA%\Programs\VTS 无面捕插件`，提供开始菜单与桌面快捷方式、卸载程序。

### 引擎与兼容性
- 60Hz 注入、叠加式跟随、待机动作池（25 条动作 / 情绪目录）、眨眼 / 呼吸、安全限幅、头部仲裁与视线锁定。
- VTube Studio WebSocket 协议客户端：唯一 requestID 挂起表，正确丢弃过期注入回包。
- Win32 输入层：光标采样、Raw Input 相对位移、全屏 / 锁光标判定、位置与加速度路由。
- 与旧版共用 `vts_config.json`、`vts_token.txt` 与数据目录，升级不丢配置。

### 测试与构建
- `go vet ./...`、`go build ./...`、`go test ./...`（config / engine / motion / state / ui / vts）通过。
- GitHub Actions（`windows-latest`）自动执行测试并构建安装包、控制台 CLI 与便携 ZIP。

### 已知限制
- 见 [README.md](README.md) 的「已知限制」与 [go/README.md](go/README.md)。
