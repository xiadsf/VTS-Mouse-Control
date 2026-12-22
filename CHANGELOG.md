# 更新日志

## 0.4.2 (2026-12-04)

**新增项目图标，替换窗口 / 任务栏 / 启动快捷方式的图标。**

### 改动
- 新增 [icon.ico](icon.ico)：靛蓝渐变圆角方块（对齐 `webui` 主色 `#4f46e5`）+ 白色鼠标指针
  + 右上角「注视焦点」圆点与两道朝向指针的弧线，表达「模型视线跟随鼠标」。
  内含 16 / 24 / 32 / 48 / 64 / 128 / 256 共 7 个尺寸。
- [gui.py](gui.py)：`webview.start()` 传入 `icon=icon.ico`（文件缺失时传 `None`，界面照常启动）。
  此前未设置图标，窗口与任务栏显示的是 `pythonw.exe` 的默认图标。
- `VTS Plugin.lnk`：`IconLocation` 由空（沿用 `wscript.exe` 图标）改为 `icon.ico,0`。

### 后续（仓库维护，未发版）
- **彻底移除 `VTS Plugin.lnk`**：该快捷方式内嵌本机路径与计算机名，不应入库。
  已用 `git filter-branch` 从全部 refs（master + 7 个 tag）移除 `*.lnk`，删除 `refs/original`、
  `reflog expire --expire=now --all`、`gc --prune=now`，工作区文件一并删除。
  启动方式改为直接运行 [run.vbs](run.vbs) / [run.bat](run.bat)。
  - 验证：`git log --all --name-only` 与 `git rev-list --all --objects` 均无 lnk；
    `git fsck --full` 无 dangling / unreachable；对象数 163 → 132。
  - 逐 commit 对比备份（master 18 个提交 + 7 个 tag）：提交元信息与 tree 内容除 lnk 外**完全一致**。
  - 注意：所有被重写的提交 hash 已变化（master `a3fd102` → `ffb230e`，
    v0.1.3 / v0.2.0 / v0.2.1 / v0.2.2 同步更新；v0.1.0~v0.1.2 指向的提交本就不含 lnk，未变）。
    仓库无远程，无需 force push。

### 验证
- 各尺寸帧导出核对：16px 下指针与圆点仍可辨认，32px 及以上清晰。
- 真机启动 `gui.py` 后读取窗口图标位图：`WM_GETICON` 的 big（32×32）与 small（16×16）
  与 `icon.ico` 对应帧**像素 100% 匹配**；`webview` 未设置 AppUserModelID，
  任务栏按钮图标直接取自窗口图标。
- 快捷方式属性回读：`IconLocation = D:\vts_无面捕插件\icon.ico,0`，`TargetPath` / `Arguments` 未变。
- 任务栏目视确认未做：验证时前台是全屏游戏，任务栏被遮挡。

## 0.4.1 (2026-12-04)

**引擎缺陷修复：`VTSClient.request()` 在注入工况下取到过期回包。**

### 问题
「从 VTS 读取」在引擎运行时恒为 0 个表情 / 热键，「模型自带表情」通道因此无法配置。
根因在 [main.py](main.py) 的 `VTSClient.request()`：暂停后台 drain 后委托
`pyvts.request()`，而后者只 `recv()` 一次；引擎每秒注入 60 帧、VTS 每帧都回
`InjectParameterDataResponse`，缓冲区里堆满注入回包，于是取到的是过期回包。
雪上加霜的是 `requestHotKeyList()` / `requestTriggerHotKey()` 与注入请求共用
pyvts 默认的 `requestID = "SomeID"`，即使按 requestID 匹配也无法区分。

### 改动
- `VTSClient.request()` 改为自行发包并循环 `recv()`：
  1. 暂停后台 drain（避免并发 `recv`）；
  2. 给每条请求生成唯一 `requestID`（`vtsplugin-<毫秒时间戳>-<序号>`，VTS 原样回显）；
  3. 循环取包直到 `requestID` 命中，或 `messageType` 命中推导出的响应类型
     （`XxxRequest` → `XxxResponse`，用于兜底 VTS 不回显 requestID 的情况）；
  4. 其余回包（含全部 `InjectParameterDataResponse`）直接丢弃并计数；
  5. 单次请求最长等 5 秒，超时抛 `asyncio.TimeoutError` 并在日志里带上丢弃条数；
  6. `finally` 中恢复 drain（正常返回与异常路径都会恢复）。
- 注入主循环（`send()` fire-and-forget + 后台 drain）**未改动**。

### 验证
- `python -m py_compile main.py` 通过；`python selftest.py` 全部自测通过。
- 真机端到端（VTS 运行、60fps 注入持续进行时）：
  - `list_expressions()` 连续 3 次均返回 `ExpressionStateResponse`、**22 个表情**，单次耗时约 6ms；
  - `list_hotkeys()` 连续 3 次均返回 `HotkeysInCurrentModelResponse`、**20 个热键**；
  - `set_expression(True/False)` 返回 `ExpressionActivationResponse`、无 `errorID`，
    表情 `active` 依次变为 `true` → `false`（已还原）；
  - `trigger_hotkey()` 返回 `HotkeyTriggerResponse`、无 `errorID`，
    ToggleExpression 触发一次 `active=true`、再触发一次回到 `false`（已还原）；
  - 真实 `engine_loop()` 下触发「从 VTS 读取」：`VTS 探测：22 个表情 / 20 个热键`，
    `status.vts_probe` / `model_expressions` / `model_hotkeys` 均有数据；
    测试前后 `vts_config.json` 哈希一致（`DE1C4434…DED88`），未改动用户配置。

## 0.4.0 (2026-12-04)

**前端 GUI 整体重构：tkinter 自绘 → pywebview 壳 + Web 前端，设计语言彻底更换。**

### 问题
1. 界面是 0.2.3 起沿用的「黑白灰极简」tkinter 自绘控件：触发区偏小、滑块只能拖不能精确键入、
   危险操作一键生效没有确认、视觉多年未变。
2. 三个已知交互缺陷一直未修：
   - 「打开标定向导」调 `self.toast(...)`（`Toast` 实例不可调用）→ 必抛 `TypeError`；
   - 日志页只在 `len(logs)` 变化时重填，引擎日志满 200 行后**永久停止刷新**；
   - 「清空显示」只清控件，下一轮轮询立刻把 200 行全部填回。
3. 「恢复本页默认」在「鼠标跟随」页只恢复 `follow.*`，同页的 `blend.*` / `focus.*` / `spring.*`
   不会被恢复，与按钮文案不符。
4. 「关于」页模型信息、表情通道探测结果是构建期快照，必须重进页面才更新；
   「手动中心 X / Y」也必须重进页面才出现。

### 改动
- **架构**：`gui.py` 重写为 pywebview 宿主（WebView2 内核），加载 `webui/index.html`；
  引擎仍在后台 daemon 线程 `asyncio.run(E.engine_loop())`，仍与界面共享同一个 `AppState`，
  **无 HTTP / 无 IPC**。前端通过 `window.pywebview.api` 调用 `Api`。
- **并发安全**：pywebview 的 `js_api` 回调是多线程的，而 `main.py` 的 `save()` 文件写在锁外；
  宿主用一把 `io_lock` 串行化所有配置写入与落盘（300ms 防抖 + `save_now`）。
- **写入夹取**：`set_config` 写之前按 `CONFIG_LIMITS` / 动作池规则夹取并定型
  （旧版绕过 `sanitize()`，越界值会先落盘）。
- **设计语言**：新增 `webui/styles/tokens.css` 令牌体系（颜色 / 字体 / 4px 间距 / 圆角 /
  5 级阴影 / 动效 / 层级），「现代圆润卡片 · 靛蓝主色」，亮/暗双主题；组件层禁止写死颜色。
  规范文档：[webui/样式规范.md](webui/样式规范.md)。
- **交互**：开关整行可点、触发区 ≥ 40px、滑块旁带精确数值框、页头固定（保存按钮始终可达）、
  自绘下拉框支持键盘、危险操作（恢复默认 / 批量停用）加二次确认弹窗。
- **响应式**：窗口宽度 < 980px 侧栏自动收成图标条、控件单列、动作池表格转卡片列表；
  窗口尺寸按系统 DPI 换算后落在工作区内（修复高分屏下窗口压到任务栏）。
- **修复**：标定按钮 toast 异常；日志页改为按累计行数判断新日志（满 200 行仍刷新）；
  「清空显示」只隐藏已有输出；「恢复本页默认」改为真正按页恢复
  （follow → follow / blend / focus / spring，idle → idle / emotion / beat，game → game）；
  关于页模型信息与表情探测结果改为实时刷新；「手动中心 X / Y」随 `center_mode` 即时显隐。
- **新增**：`reload_config`（从磁盘重新载入 —— 标定向导是子进程写配置，父进程内存会变旧）。
- 依赖：`requirements.txt` 增加 `pywebview>=6.2.1`。

### 已知问题（引擎侧，0.4.0 未修改 → 已在 0.4.1 修复）
- **「从 VTS 读取」恒为 0 个表情 / 热键**，导致「模型自带表情」通道无法配置。
  根因在 [main.py](main.py) 的 `VTSClient.request()`：暂停后台 drain 后只 `recv()` 一次，
  而引擎每秒注入 60 帧、VTS 每帧都回包，缓冲区里堆满 `InjectParameterDataResponse`，
  于是取到的是过期回包（`requestID=SomeID`）而不是本次请求的响应。
  - 实测证据：空闲时 `ExpressionStateResponse`（22 个表情）；处于注入工况时同一请求返回
    `InjectParameterDataResponse`（0 个）；改为「按 requestID 循环取包」后恢复 22 个（丢弃 1 条过期回包）。
  - 影响范围：`list_expressions` / `list_hotkeys` / `trigger_hotkey` / `set_expression` 都走这个方法。
  - **修复见 0.4.1**：`request()` 改为唯一 `requestID` + 循环取包 + 超时，实测注入工况下
    稳定返回 22 表情 / 20 热键。`python main.py --probe-vts` 仍可作为独立的只读导出工具。

### 验证
- 静态核对：旧版暴露的 94 条配置路径全部出现在 `webui/scripts/schema.js` 且存在于
  `default_config()`；页面 id、按钮 action、图标名、CSS 令牌引用全部一致。
- 运行探针（pywebview 真窗口，`STATE.save` / `STATE.log` 打成内存版，**未写用户配置**）：
  **53 项检查全通过** —— 7 个页面渲染、实时读数、开关 / 滑块 / 数字框 / 下拉框写入、
  越界夹取与回写、条件渲染、动作池 25 行与分组折叠、试播、表情映射 9 个下拉、
  确认弹窗、多段恢复默认、亮/暗主题、侧栏折叠、日志分级与清空、复制路径、
  940px / 700px 响应式（侧栏自动收起、无横向溢出）、窗口落在工作区内、无 JS 错误。
- `python selftest.py`：**17 节 166 项全 OK / 0 FAIL**（`main.py` 未改动）。
- 用户活配置 `C:\dsh-work\airi-py\vts_config.json` 全程未被改写（mtime 与 `enter_s 0.85` /
  `output_gain 0.70` / `gain_y 0.35` 等原值保持不变）。

## 0.3.5 (2026-11-24)

**R9 剩余工程项：配置版本缓存 + 错误路径可观测。**

### 问题
1. `engine_loop` 每帧 `STATE.snapshot()` → `copy.deepcopy` 整棵配置树（含 25 个动作条目），
   60fps 下每秒 60 次，纯属浪费。
2. `CurrentModelRequest` 失败是静默 `except: pass`；模型名 / 参数数 / 热键数
   只有命令行能看到，「换模型后行为不对」时无从下手。

### 改动
- `AppState` 新增 `revision`：`save()` / `replace()` / `reset()` 各递增一次；
  GUI 的 `set_cfg()` 也立刻递增（不等 300ms 落盘，保证改设置**下一帧**生效）
- `engine_loop` 缓存快照：只有 `STATE.revision` 变化时才重新 `snapshot()`，
  其余帧复用同一个 dict
- 连接时记录 `model` / `model_id` / `model_params`（`numberOfLive2DParameters`）；
  `CurrentModelRequest` 失败改为写日志而不是静默
- 探测（「从 VTS 读取」）时记录 `model_hotkeys` / `model_expressions`
- 「关于」页新增「当前模型」卡片：模型名、参数数、热键数、表情数（0.3.5 · R9）

### 验证
- 真机端到端（临时配置）：引擎跑 2 秒，114 帧**复用同一个 cfg 对象**；
  模拟 GUI 改配置并递增 revision 后，0.6 秒内出现**新对象**，仍 60fps
- `python selftest.py`：**17 节 166 项全 OK / 0 FAIL**（T8 没有新增节；
  T1 / T5 已按上一份文档 R9-3 把「停手淡出」「同时动作数 ≤2」正式纳入第 12 / 15 节）

## 0.3.4 (2026-11-24)

**R8：未用通道（FacePositionZ / TongueOut）与安全限幅标定。**

### 问题
`PARAM_ORDER` 有 18 个参数，但 `FacePositionZ` 与 `TongueOut` **从未被写入**；
`safe.*` 的四个阈值（Y 18° / Z 25° / 身体 8° / FacePositionY 10°）是本机实测硬编码，
换模型后「Y 轴拉长 / 莫名张嘴」可能就不在同一个数值上。

### 改动
- `follow.position_z_amp`（默认 **0** = 不启用，范围 0–5）：按「视线偏离中心的距离」
  给一点前后透视（越往边上看 = 越靠近），对应 AIRI view-control 的 scale 语义
- 新增动作 **「俏皮吐舌」**（`airi-tongue`，face 层，权重 0.2），写 `TongueOut`；
  通过 `default_enabled: False` **默认关闭**（不是所有模型都绑了这个参数）。
  `default_actions_cfg()` 现在尊重该字段，动作池 24 → **25**（动作 15 → 16）
- 新增 **`--calibrate`**：逐轴（Y / Z / 身体 / FacePositionY）把正弦推到当前阈值（每轴 2.4s），
  让用户看着模型确认后输入新值；**无改动则不写配置**，有改动则先写
  `vts_config.backup-<时间戳>.json` 再 `STATE.replace()` 写回
- GUI「基础设置」新增「安全限幅标定」卡片：按钮以**独立控制台**启动向导
  （需要交互输入，不能塞进 tkinter 主线程），并提示先「暂停注入」避免双注入

### 验证
- 真机（VTS 8001）跑 `--calibrate`：4 轴各推 2.4s 正弦，模型被正常驱动；
  全部回车 → 输出「没有改动，未写入配置」，**配置文件 MD5 不变**
- 输入 `16` 走写回路径：生成 `vts_config.backup-20261124-182231.json`、
  `safe.face_angle_y` 变为 16、脚本内复制备份还原后 **MD5 与原始一致**
  （测试产物已删除）
- `selftest.py` 新增第 17 节 10 项断言：默认值、夹取、吐舌默认关闭/其它仍开启、
  `amp=0` 时 `FacePositionZ` 恒为 0、`amp=2` 时被写入且不越界、
  `TongueOut` 输出、`calibrate` 是协程、4 个轴与参数对应

`python selftest.py`：**17 节 166 项全 OK / 0 FAIL**。

## 0.3.3 (2026-11-24)

**R7：输入中心语义与死区。**

### 问题
位置模式以**屏幕中心**为原点（`px = nx × sensitivity`），加速度模式以**虚拟原点**为原点
（位移积分、衰减回 0）。两者直接线性混合，等于切换时把 pos 平移到 0 —— 模型会先飘一下。
死区也没有：中心附近的微抖会让模型「呼吸式」地晃。

### 改动
- 新增 `follow.center_mode`（默认 `screen` = 0.2.9 行为 / `last` / `manual`）、
  `follow.manual_center_x` / `manual_center_y`（manual 模式的原点）、
  `follow.deadzone`（默认 0，范围 0–0.15）
- `InputRouter`：进入加速度模式的那一帧（边沿触发）锁定位置为原点；`last` 模式用它，
  `manual` 用配置值，`screen` 恒为 0
- **关键修复**：中心随模式权重一起插值，且合成放在 `build_pose`
  的 `(px − cx×(w)) × (1−w) + acc×w` 里 —— 之前只改 router 的 tx 是无效的，
  因为 `build_pose` 一直自己重算目标、忽略 router 的返回值（调完自测才发现）
- 死区在归一化之后、映射之前应用：`|v| ≤ dz → 0`，否则线性搬移到 `(a−dz)/(1−dz)`
- GUI「鼠标跟随 → ④ 手感」新增原点下拉 + 死区滑杆；manual 模式额外显示两个中心输入

### 验证
`selftest.py` 新增第 16 节 9 项断言：默认值、非法模式纠正、死区夹取、
死区内输入归零、**来回切 10 次阶跃 1.33°（< 2°）**、
`last` 与 `screen` 的切换过程确实不同、缺键时 `sanitize` 补回默认。
屏幕中心 + 死区 0 时与 0.2.9 逐帧一致（公式在 center=0 时与旧式逐字等价）。

`python selftest.py`：**16 节 155 项全 OK / 0 FAIL**。

## 0.3.2 (2026-11-24)

**R5：动作互斥层与交叉淡化上限。**

### 问题
`_start()` 每次把旧动作压进 `self.fading`，而 `fading` 是**无上限的列表**。
短动作（眨眼 260ms）撞上长 `crossfade_ms`（800ms）时会同时叠 3 个以上，
表情与肢体「糊」在一起；且没有 layer 概念，眨眼 / 情绪 / 肢体可以同时播。

### 改动
- `ACTION_CATALOG` 的 24 个动作各加 `layer`：
  `curve`（3 条 MAGIC 片段）/ `body`（点头、摇头、歪头、环视、深呼吸）/
  `face`（扫视、抬眉、浅笑、哈欠、鼓腮）/ `blink`（眨眼、双眨）/ `emotion`（9 种情绪）
- 新增 `idle.max_fading`（默认 **1**，范围 0–8；0 = 不做交叉淡化）
- `_start()`：**同层互斥**（同层旧动作直接丢弃）+ 数量上限（超出丢弃最旧的）
- 跨层仍可叠加（眨眼 + 身体 + 情绪各自独立，符合 AIRI 的 blink / emotion 独立层语义）

### 验证
`selftest.py` 新增第 15 节 9 项断言：默认上限、越界夹取、24 个动作都有 layer、
同层互斥、跨层可叠加、`max_fading=0` 时不保留、**60 秒运行同时动作数 ≤ 2**、
`MouthSmile` 不超过 1.0、preview 首帧仍受 fadeWeight 约束（不硬切）。

`python selftest.py`：**15 节 148 项全 OK / 0 FAIL**。

## 0.3.1 (2026-11-24)

**R4：常驻待机曲线分段随机。**

### 问题
`IdleEngine` 的 `curve_t` 单调累加、`MotionBank.sample` 用 `t_ms % total` 取模，
所以 `idle-calm` 永远从 0 播到 64.5 秒再回到 0 —— 观感上是「每 64.5 秒一模一样地循环一次」，
后半段（如果随机进入本可以看到的部分）永远走同一个顺序。
AIRI 的 MAGIC 片段是随机截取一段（动作池里的 `offset` 就是干这个的），但常驻曲线没有。

### 改动
- 新增配置 `idle.curve_loop_mode`（默认 `loop` = 0.2.9 行为 / `segment`）、
  `idle.curve_segment_min_ms`（默认 8000）、`idle.curve_segment_max_ms`（默认 20000）
- `IdleEngine._sample_curve()`：`segment` 模式下维护 `curve_offset` + `curve_elapsed`，
  段到时随机换起点；段间用 `crossfade_ms` 对**新旧两段同时采样**并按 `cubism_ease` 混合
  （不是把增益降到 0 再升起来，那样会有可见的塌陷）
- `loop` 模式逐帧结果与 0.2.9 完全一致（`curve_t` 仍驱动呼吸相位，没有改动）
- 按交接文档 T4 的范围**未加 GUI**：需要时手动把 `idle.curve_loop_mode` 改成 `segment`

### 验证
`selftest.py` 新增第 14 节 7 项断言：默认 loop、非法值纠正、段长交换、
loop 下 offset 恒为 0、segment 下 20 秒换段 6 次、播放位置确实改变、
**段间最大跳变 1.96° vs loop 1.40°**（交叉淡化没有引入硬跳变）。

`python selftest.py`：**14 节 139 项全 OK / 0 FAIL**。

## 0.3.0 (2026-11-24)

**R2：模型自带表情 / 热键通道 —— 情绪不再只能靠 18 个参数硬凑。**

### 阶段 A：先探测，再实现
新增 `--probe-vts`（只读），把当前模型 / 热键 / 表达式打成 JSON。
实测结果（xiunvshaonv）：

```json
"model":     { "modelName": "xiunvshaonv", "numberOfLive2DParameters": 139 },
"hotkeys":   { "availableHotkeys": [
    { "name": "可怜1", "type": "ToggleExpression",
      "file": "可怜眼 开关.exp3.json", "hotkeyID": "e5442f214a814981bac7c4faccf0f52d" } ] },   // 20 项，19 Toggle + 1 RemoveAll
"expressions": { "expressions": [
    { "name": "可怜眼 开关", "file": "可怜眼 开关.exp3.json", "active": false,
      "parameters": [ { "name": "Param6", "value": 1.0 } ] } ] }                                 // 22 项
```

**字段名以实测为准**：VTS 的 JSON 用 camelCase（`expressionFile`），
而 Rust crate 文档写的是 snake_case —— 两者不一致时必须实测。

### 改动
- `VTSClient` 新增 `list_hotkeys` / `list_expressions` / `trigger_hotkey` /
  `set_expression` / `apply_emotion`（含热键名→ID 缓存）
- 新增配置 `emotion.channel`（`params` 默认 / `expression` / `hotkey`）、
  `emotion.release_on_end`（默认 True）、`emotion.expression_map`（9 个情绪 id → 文件名 / 热键名）
- `IdleEngine` 新增情绪事件队列（引擎线程同步执行，不能 await，由 `engine_loop` 取走发送）；
  `gesture_pose(..., native=True)` 对情绪动作返回空 → 原生通道下不再写嘴 / 眉参数
- **逐动作判定**：映射表里没配的情绪仍走参数近似（整体关闭会让未映射的情绪变成空动作）
- **失败回落**：一次 `errorID` / 异常后置 `emotion_native_ok = False`，后续情绪改走参数近似并写日志
- GUI「待机动作」页新增「表情通道」卡片：通道选择、释放开关、「从 VTS 读取」按钮、9 行映射下拉

### 修掉的 bug（端到端才暴露）
1. **并发 recv**：后台 drain 正在 `async-for` 时调 `request()`（内部也是 recv）会抛
   `ConcurrencyError: cannot call recv while another coroutine is already running recv`。
   修复：`request()` 先暂停 drain、拿到回包后恢复（实测恢复后 60fps 收发正常）。
2. **退出泄漏**：引擎停止时正在播放的表情会永久留在模型上。
   修复：`engine_loop` 的 `finally` 里先释放 `active_emotion` 再关闭连接。

### 验证
- 真机（VTS 8001，xiunvshaonv）：`apply_emotion` 激活 → 查询 `active` 出现该文件 →
  关闭 → 从 `active` 消失；热键切换同样正确
- 真机端到端（临时配置，不动用户配置）：引擎跑 7 秒，
  日志出现成对的 `触发原生表情 / 释放原生表情`，60fps 稳定；
  停止后查询 VTS，`可怜眼 开关.exp3.json` 已不在激活列表
- `selftest.py` 新增第 13 节 17 项断言（默认通道、白名单、映射清洗、9 个情绪、
  native 只影响情绪、事件队列顺序、未映射回落、`release_on_end=False`、
  真实发出的字段名、热键名解析、缺失映射不发请求）

`python selftest.py`：**13 节 131 项全 OK / 0 FAIL**。

## 0.2.11 (2026-11-24)

**R9-2：`--scope` 分层可视化。**

### 问题
R1（让权）与 R3（锁定）之后，头部角是 6 个图层合成出来的结果，
只盯着模型看无法判断「是谁在动」，调参只能靠猜。

### 改动
- `IdleEngine` 新增 `self.last_layers`（`curve` / `gesture` / `breath` / `blink`），
  **不改 `update()` 的返回签名**（`selftest.py` 里有大量 `ie.update(...)[0]`）
- 统计口径：每层当帧头部角（`FaceAngleX/Y/Z`）的**绝对值峰值**，且按 R1 让权系数缩放
  —— 也就是「实际生效」的贡献，而不是「意图」贡献。`blink` 统计眼开合量
- `build_pose` 的 `info` 新增 `layers`（含 `beat` 与 `follow`）；
  `follow` = `max(|head_x|, |head_y|) × fw`，即跟随层真正写进姿态的量
- 新增 CLI：`--scope`（默认 20 秒，`--scope-secs` 可调），**不连 VTS 也能跑**，
  走与 `build_pose` 完全相同的合成路径，每 100ms 打一行定宽数值
- 输出走 `print` 而不是 `STATE.log`，避免刷爆日志

### 验证
- `python main.py --scope --scope-secs 12` 正常输出 6 列数值；
  静止时 `curve` 约 6.66°、`follow` 为 0
- 关闭 `focus.enabled` 后 `follow` 层满幅精确等于 **12.60°**（30 × 0.70 × 0.60），
  与交接文档 §4 的实配口径一致
- 跟随时 `curve` 降到静止时的 54%（= `curve_while_follow 0.85` × 让权 `0.64`），
  与 R1 的相乘语义一致；`--diag` 行为未变

## 0.2.10 (2026-11-24)

**R6：加速度模式 `moving` 解耦 —— 停手后跟随能真正淡出。**

### 问题
0.2.9 及以前，`build_pose` 里只要 `mode_w > 0.05` 就强制 `moving = True`（[main.py:1790](main.py#L1790) 的旧代码）。
后果：`follow_weight` 永远停在 1.0、`blend.exit_s` 永不生效、
`curve_while_follow` / `action_while_follow` 长期被压到 0.85 / 0.70，
用户停止操作后模型永远处于「跟随淡入完成」状态，没有回到待机原型的过渡。

### 改动
- 新增配置：`game.input_intent_release`（bool，默认 **False** = 0.2.9 行为）、
  `game.input_intent_window_ms`（默认 **100**，范围 20–1000）、
  `game.input_intent_threshold`（默认 **6.0** counts，范围 0–200）
- `InputRouter` 新增 `intent_acc`：按 `exp(-dt/window)` 衰减的位移累计，
  `last_diag` 增加 `intent` / `intent_acc`。判定只用**位移累计**，不用事件数（噪声下事件数可能恒 >0）
- `build_pose`：开启后 `moving = diag["intent"]`；`mix_w` 与判定完全解耦（它只管限幅/增益插值）
- `sanitize()` 新增 `_as_bool()`：`bool("false")` 是 True，手改 JSON 写字符串会静默开开关，
  现在按字符串语义解析（"1"/"true"/"yes"/"on" 为真）
- GUI「全屏游戏 → ② 加速度手感」新增开关 + 判定窗口 + 判定阈值

### 验证
`selftest.py` 新增第 12 节 9 项断言：默认关闭、越界夹取、bool 归一化、
意图判定（6 counts → True、停手 3 秒 → False）、`mode_w` 不受影响、
`FollowBlender` 按 `exit_s` 淡出到 <0.05（实测 1.22s / exit_s 1.40s）、
端到端「开启→淡出 / 关闭→恒在跟随」。

`python selftest.py`：**12 节 114 项全 OK / 0 FAIL**。

## 0.2.9 (2026-11-24)

**R1 合成仲裁 + R3 视线锁定**：补上 AIRI 的「装配图」，而不是继续加零件。
来源：[AIRI复刻差距与改进计划_交接文档.md](AIRI复刻差距与改进计划_交接文档.md) 的 R1 / R3。

### 问题（实测）
用项目自己的 `build_pose` 跑 60 秒合成，配置取当前 `vts_config.json`
（`follow ±30`、`output_gain 0.70`）：

| 指标 | 修复前 | 修复后 |
|---|---|---|
| 合成后 `FaceAngleX` 贴到 ±30 限幅的时间 | 12.4% | **0.0%** |
| `FaceAngleY` 撞 18° 安全限幅的时间 | 7.9% | **0.0%** |
| 静止目标（0.8）下 `FaceAngleX` 标准差 | 4.74° | **0.35°**（counter 0.85） |

根因：待机曲线头部峰值 **29.5°**，而跟随层满幅只有 **21°**（30 × 0.70），
三层纯加法合成后经常顶满限幅，此时鼠标再动输出也不变 —— 观感就是
「模型自己在动，不理鼠标」。VTS 只有注入、没有 weight / release，所以混合必须自己做。

### 改动
- **曲线拆通道**：`curve_to_pose` 拆成 `curve_head_pose`（FaceAngleX/Y/Z）与
  `curve_face_pose`（身体 / 位移 / 眼开合 / 嘴），`curve_to_pose` 保留为两者并集（旧接口不变）
- **头部让权（R1）**：`IdleEngine.update` 新增 `follow_layer` 参数，底盘头部按
  `1 − idle.curve_follow_suppress × follow_layer` 收缩（默认 0.6 → 40%），
  嘴 / 眼 / 身体 / 位移不受影响。`blend.follow_gain` 调小时让权同步变小
- **头部仲裁（R1）**：`build_pose` 里跟随层先占位，底盘头部只在 `限幅 − |跟随|`
  的余量内叠加，跟随永远不会被底盘挤掉；余量为 0 时底盘头部自动退场
- **视线锁定（R3）**：复刻 AIRI `view-target.ts` 的
  `eyeX = clamp(target − headX × counter)`。VTS 没有独立眼球参数，抵消量落在
  `FaceAngleX/Y` 上：跟随时把底盘头部残余从最终角度减掉，视线落在鼠标方向。
  `focus.view_target`（默认开）+ `focus.view_target_counter`（默认 0.85）。
  **歪头（FaceAngleZ）不参与锁定**，保留一点活人感
- GUI：「鼠标跟随」页 ⑤ 卡片新增视线锁定开关与强度；「待机动作」页
  MAGIC 曲线卡新增跟随让权滑杆
- `selftest.py` 新增第 11 节（6 项断言）：曲线拆分等价性、让权比例、
  跟随斜率 ≥70% 满幅、合成后贴顶 <1%、静止目标视线抖动下降、counter=0 向后兼容

### 向后兼容
`idle.curve_follow_suppress = 0` 且 `focus.view_target = false` 即完全回到 0.2.8 行为；
不跟随（`follow_weight = 0`）时让权与锁定都不生效，待机动作与之前逐帧一致（自测有断言）。
旧配置缺这两个键时由 `sanitize()` 补默认值。

### 验证
`python selftest.py` 11 节 **104 项全 OK / 0 FAIL**（未连 VTS）。

## 0.2.8 (2026-11-23)

**动作池按 AIRI 来源分组，组头可折叠**。

### 改动
- `ACTION_CATALOG` 的 24 个动作按 tag 分成两组：
  **动作**（15 个，含 MAGIC 曲线片段与过程化手势）与 **情绪**（9 个 AIRI Emotion）
- 组头是自绘行：16px 折叠箭头 + 组名 + 右侧等宽计数「已启用 / 总数」；
  点击整行折叠或展开，悬停有轻微底色（12px 上下留白，行高 36）
- 折叠状态在本次会话内保留；切换亮/暗主题会重建界面，但状态不丢
- 组内用细分割线，组与组之间留 16px + 一条细线；折叠只收起本组行，
  不吞掉下一组的标题与分割线
- 工具栏「启用 / 停用表情组」改名「启用 / 停用情绪组」，与组名一致；
  动作池副标题补充「点组名可折叠」

### 验证
- 组头计数：动作 13 / 15、情绪 0 / 9（读取当前配置）
- 折叠后本组 104 / 62 个控件全部隐藏，展开恢复；点击组头即切换
- 动作开关联动组头计数：关掉一个 → 12 / 15，打开 → 13 / 15
- 切换主题重建后，折叠状态与计数保持
- 亮色、暗色截图核对：组头、计数、折叠后的卡片收尾均正常

## 0.2.7 (2026-11-23)

**界面打磨（unslop pass）**：只改 gui.py 与文档，功能与配置不变。

### 审计结论
轻度 slop：没有颜色 / 文案类问题（无渐变、无发光、无 emoji、无浮夸词），
问题集中在字重、间距、图标尺寸，以及缺少一个只有本产品才有的内容时刻。

### 改动
- **字重**：页标题、卡片标题、数值、按钮全部回到 normal，层级由字号与颜色承担；
  仅品牌字保留 bold。字号收敛为 8 / 9 / 10 / 11 / 18 / 20 六档（7pt 并入 8pt）
- **间距**：设计值回到 4px 网格——卡片 padding 20、卡片间距 16、卡片圆角 16；
  导航行 36、行间 2、分组标题 24 / 8；表格行 12 / 8；页底 48
- **侧栏**：宽 240（原 208）；分组名改常规字距（原来的「工 作 台」靠空格模拟 tracking）
- **图标**：统一 16（内联）/ 18（导航）、描边 1.5；统计磁贴去掉装饰图标
- **页头**：动作分级为主按钮 / 描边 / 纯文字；「暂停 / 启动注入」改为
  随状态切换的「暂停注入 / 启动注入」
- **统计磁贴**：只放数字——连接 / 帧率 / 叠加权重 / 动作池（仅连接带语义状态灯）；
  「当前动作」移到实时数据下方作为文本行；数值改用 Consolas 等宽（仪表盘签名）
- **数字格式**：整数不带 .0（2200.0 → 2200）；角度改用「X · Y」单行
- **控件**：输入框 / 下拉框 36 高、按钮 36 / 32 高、圆角统一 8

### 未做
- 「总览实时角度轨迹」作为唯一产品时刻：按 skill 对轻度 slop 的默认做法，
  只作为建议写进报告，本轮不实施
- Tk 不支持 tabular-nums 与键盘焦点环，等宽数字只用于纯数字位置

### 验证
- py_compile 通过；功能自测（开关 / 滑块 / 下拉 / 切页 / 数值提交 / 主题 /
  侧栏收起 / 保存）全部通过
- 亮色、暗色、待机动作、基础设置逐页截图核对

## 0.2.6 (2026-11-23)

**加速度输出强度改为 X / Y 轴分别调节**。

### 1) 配置
- 新增 game.gain_x / game.gain_y（0–2，默认 1.0），替代原来的单轴 game.output_gain
- sanitize() 做一次性迁移：旧配置里的 output_gain 会乘到 gain_x / gain_y 上并删除该键，
  升级后幅度保持不变；保存后的配置不再出现 output_gain
- CONFIG_LIMITS 换成 game.gain_x / game.gain_y（0–2）

### 2) 映射
- build_pose() 分别插值两条强度：
  gain_x = follow.output_gain*(1-w) + game.gain_x*w，gain_y 同理；
  ax_deg 用 gain_x、ay_deg 用 gain_y，focus-bias 的 head / body 也各走对应轴
- 位置模式仍由 follow.output_gain 统一控制，不受影响

### 3) GUI
- 「全屏游戏 → ③」把原来的单个「加速度输出强度」滑块换成并排的
  「X 轴输出强度 / Y 轴输出强度」两个滑块

### 验证
- selftest 新增 4 项并全部通过：X/Y 同时为 0 不输出、X=0/Y=1 时只剩 Y 轴输出、
  默认值、旧 output_gain 迁移
- 原有限幅与位置模式回归测试不受影响

### 说明
- 分别调强度的典型用法：Y 轴过冲时把 gain_y 调小（如 0.6），X 保持 1.0；
  「最大偏转」仍作用于两轴共用的归一化上限

## 0.2.5 (2026-11-23)

**加速度模式支持独立的 X / Y 输出上下限与强度**。此前加速度只能借用位置模式的
上下限，且「鼠标跟随」页的 follow.sensitivity 会串到加速度输出上。

### 1) 新配置（game.*）
- game.x_min / x_max / y_min / y_max：加速度输出的角度范围（度）。
  默认 **-30 / 30**、**-10 / 15**（与本机位置模式取值一致，升级后观感不变）
- game.output_gain：加速度输出整体强度（0–2，默认 1.0）
- CONFIG_LIMITS 补上对应范围；sanitize() 里补上下限交换，防止填反

### 2) 映射逻辑
- build_pose() 按模式权重 w 对**角度范围与强度**插值：
  lim = follow.lim*(1-w) + game.lim*w，gain 同理；
  w=0 与旧行为逐值一致，w=1 用加速度专属范围，切换过程不跳变
- 目标合成也拆开：位置分量用 follow.sensitivity，加速度分量用
  game.sensitivity（已在 InputRouter 内换算成 vx/vy），不再互相串扰
- 加速度的 eye / head / body 分配仍走 focus-bias，只是换用插值后的 half-range

### 3) GUI
- 「全屏游戏」新增 **③ 加速度输出的角度范围与强度** 卡片：四个角度输入框 +
  输出强度滑块 + 模式区别说明；原「原理说明」顺延为 ④

### 验证
- selftest.py 新增 5 项且全部通过：
  加速度 X / Y 受限、上下限确实改变幅度、output_gain=0 不输出、
  位置模式仍用 follow 上下限、默认值已写入默认配置
- 界面截图核对：四个输入框、强度滑块与说明文字渲染正常

### 说明
- 「最大偏转」（game.max_offset）仍是映射前的归一化上限；
  最终角度由新增的上下限与强度决定
- 若你之前把 follow.sensitivity 调离 1.0，加速度幅度会随之变化
  （现在只由 game.sensitivity × game.output_gain 决定）

## 0.2.4 (2026-11-23)

**修复：强制 / 自动加速度模式完全没有跟随**（Raw Input 的隐藏窗口与消息泵不在同一线程）。

### 根因
- `RawMouseSource` 在引擎线程用 `CreateWindowExW` 建隐藏窗口、注册
  `RIDEV_INPUTSINK`，却另起一个线程 `GetMessageW` 泵消息。Windows 的窗口消息只会
  投递到**创建窗口的那个线程**，消息泵线程的队列永远为空 → `WM_INPUT` 从不被处理
  → `dx/dy` 恒为 0。
- 于是 `InputRouter` 虽然把模式权重切到 1（界面显示「加速度」），但虚拟注视偏移恒为
  0，位置项又被 `(1-w)` 压掉 → 模型完全不动。这正是「强制鼠标加速度模式无法跟随」。
- 0.2.0 的离线自测用 `FakeRaw.inject()` 绕过了真实消息循环，所以一直没暴露。

### 修复
- 窗口创建 + `RegisterRawInputDevices` 全部移到消息泵线程内（`_thread_main`），
  与 `GetMessageW` 同线程；`start()` 用 `Event` 等窗口就绪（最多 2s，不卡界面）。
- 新增 `RawMouseSource.stop()`：注销 Raw Input 设备 → `WM_CLOSE` 销毁窗口 →
  `PostQuitMessage` 结束泵线程；`engine_loop` 的 `finally` 调用它，
  避免 VTS 每次重连累积窗口与线程。
- 补齐 `PostMessageW / DestroyWindow / PostQuitMessage` 的 argtypes（64 位句柄不会截断）。
- `selftest.py` 新增第 10 节：验证窗口归属线程 == 泵线程、注入位移可取回。

### 验证
- 实验（真实 `SendInput` 相对移动）：修复前 `poll()` 事件数 **0**；
  修复后同一序列得到 **33 次事件 / dx=-54 dy=52**，窗口归属线程 == 消息泵线程。
- 端到端：`game.mode=accel` + 光标锁定在屏幕中心，注入真实 Raw Input 后
  `mode_w=1.00`、`vx` 正常累积、`FaceAngleX` 峰值 30°、`FaceAngleY` 峰值 18°
  （安全限幅内），确认姿态确实被驱动。
- `selftest.py` 全部通过（含新增第 10 节）。

### 说明
- 强制加速度模式是「甩动 → 朝该方向看，随后按 `game.decay_s` 回中」的**相对加速度**
  语义，不是绝对位置跟随；桌面日常用「自动」或「强制位置」更自然，
  加速度模式留给全屏游戏（光标被锁定）场景。

## 0.2.3 (2026-11-23)

**设置界面视觉重做**：只改 `gui.py` 与文档，引擎、配置键、启动方式都不变。

### 1) 设计令牌直接对齐工作台
- 取 `AI-Image-Workbench/web/css/theme.css` 的亮/暗令牌：`bg #f6f6f7`、
  `card #ffffff`、`border #e7e7ea`、`text #16181d`；强调色亮色为近黑
  `#16181d`、暗色为浅色 `#e8eaee`（与工作台一致，替代原来的蓝色 + 粉色选中态）
- 尺寸取 `components.css`：38×20 药丸开关、3px 轨道 + 14px 圆点滑块、
  8px 圆角按钮/输入框、18–20px 圆角卡片、8pt 小写字距分组标签
- 侧栏由深色改为工作台同款白色面板 + 右侧 1px 分割线；选中项是实心强调色圆角胶囊；
  收起后为 60px 图标栏（选中态画成居中圆角方块）

### 2) 自绘控件（零新增依赖）
- **抗锯齿圆角**：tkinter Canvas 没有抗锯齿，直接画圆弧锯齿明显。改为把 4 个圆角
  逐像素按覆盖率合成进 `PhotoImage`（前景/描边/底色三层混合），再与整数坐标的
  1px 直线拼成完整卡片；结果与网页的圆角观感一致，且不需要 Pillow
- 卡片、统计磁贴、按钮、输入框、下拉框、开关、滑块、徽标、导航项全部自绘；
  移除原生 `ttk.Combobox` / `ttk.Scrollbar`（无法跟随主题，圆角不可控）
- 下拉框弹出层自绘：悬停高亮、选中打勾、贴屏幕底边自动上翻、Esc/点击外部关闭
- 滚动条为细悬浮圆角条（悬停加深），不再占用内容宽度
- Toast 改为无边框 `Toplevel` + `-transparentcolor` 抠出圆角 + 淡入，浮在内容之上
- 暗色主题同时设置 `DwmSetWindowAttribute(DWMWA_USE_IMMERSIVE_DARK_MODE)`，
  标题栏跟随变暗；开关圆点随主题反向取色（亮色黑轨白点 / 暗色白轨深点）

### 3) 信息架构与可读性
- 总览：4 个统计磁贴（连接 / 帧率 / 叠加权重 / 当前动作，带状态点）+
  实时数据两列网格 + 快捷开关 + 带序号的使用说明
- 待机动作：动作表改为对齐的六列表格（启用 / 动作·说明 / AIRI 来源 / 权重 /
  时长 / 试播），行间细分割线，批量按钮与「N 个动作启用」同排
- 运行日志：深色终端卡片，时间戳弱化，错误 / 警告 / 成功按行着色
- 关于：品牌头图（版本徽标 + 三个标签）+ 技术实现 + 文件清单
- 页面按需构建：首次打开才创建控件，切换主题只重建当前页（启动 <0.6s，
  主题切换不再整窗重建 7 页）

### 验证
- `py_compile` 通过，无运行时异常
- 程序化交互自测全部通过：开关写配置、滑块回调、下拉框选择、导航切页、
  数值提交（端口 8002 → 8001 已还原）、7 页渲染、亮/暗往返、
  侧栏收起/展开（60px ↔ 208px 逻辑宽度）、保存 + Toast
- 在 1820×1032（125% 缩放）下逐页截图核对：圆角、边框、开关、滑块、下拉、
  折叠态与暗色主题均正常
- 引擎未改动，`selftest.py` 不依赖界面
- 注：联调时曾把 `blend.enter_s` 写成 1.234，已改回默认 **0.85**；
  若你此前自定义过该值，需要重新调一下（其余配置项均未被改动）

## 0.2.2 (2026-11-22)

**第二批 AIRI 数值移植**：弹簧跟随、节拍风格、MAGIC 离线扩样。
三项默认均**关闭或保持原行为**，不影响 0.2.1 观感。

### 1) 弹簧跟随（`motion-control-spring.ts`）
- 新增 `SpringFollower`：逐行复刻 AIRI 的二阶弹簧
  `k = 30 + follow×190`、`m = .75 + inertia×2.25`、
  `c = 2(1 − .75×inertia)√(km)`，半隐式欧拉，子步 ≤ 1/120s
- `GazeController` 内部按 `spring.enabled` 双路径：关闭 = 原指数平滑，
  开启 = 眼/头各两轴独立弹簧（头部刚度 ×0.55，对应 AIRI 的较慢头部）
- `inertia` 越大越欠阻尼、允许过冲（自测：低 1.000 / 高 1.441）
- GUI「鼠标跟随 → ⑥ AIRI 弹簧跟随」：开关 + `follow` / `inertia` 两个滑块

### 2) 节拍风格（`beat-sync.ts`）
- 新增 `BeatSync` 与 `BEAT_STYLES` 4 种风格：
  `punchy-v`（topYaw10/topRoll8/dip4）、`balanced-v`（6/0/6）、
  `swing-lr`（8/0/6 + swingLift8）、`sway-sine`（10/0/0 + swingLift10）
- 复刻 `scheduleBeat` / `updateTargets` / `easeOutCubic` / `releaseDelayMs=1800`；
  左右交替 V 字、swing/sway 的 Z 轴处理、按 BPM 自动切风格（<120 swing-lr，
  <180 balanced-v，否则 punchy-v）
- **无音频输入**：按 `bpm` 生成定时脉冲触发（AIRI 由音频节拍驱动），
  interval clamp [220, 2000]ms，输出叠加到 `FaceAngleY` / `FaceAngleZ`
- GUI「待机动作 → AIRI 节拍同步」：开关、风格、BPM、强度、自动切换

### 3) MAGIC 离线扩样（VAR/AR）
- 新增 `magic_gen.py`：以 AIRI 原始两条 MAGIC 数据集为训练序列，
  逐通道标准化后拟合带岭正则的 **VAR(2)**（`gram += ridge·N`，与 AIRI 一致），
  从真实残差 bootstrap 重采样迭代生成，反标准化、按字段语义裁剪、3 帧平滑
- 生成 6 条新曲线（`var-calm-01..03` / `var-excited-01..03`，各 400 帧 / 20s）
  → `airi_motions_var.json`（196 KB）；`MotionBank` 启动时自动合并加载
  （共 8 条曲线），运行时零额外依赖（numpy 仅生成阶段用）
- 新增动作 `airi-var-clip`（动作池 24 个）：从 `profile_pool` 随机挑一条 VAR 曲线播放；
  `idle.profile` 下拉扩展为 8 档；`_start` 支持动态 profile
- 生成脚本纯 JSON 走 stdout，由 PowerShell 重定向落盘（绕开 D 盘低完整性只读）

### 验证
- `selftest.py` 新增第 9 节 20 项：弹簧收敛/过冲/双路径、4 种节拍风格有限性、
  节拍回落与零输出、VAR 数据加载/采样/字段一致/幅度/随机选档。全部通过。
- 极端扫描 4 种组合（baseline / spring / beat / both）× 4 角落 × 300 帧：
  `max|FaceAngleY| = 18.00`（安全限幅内），**0 越界、0 NaN**。
- GUI 启动正常、零控制台窗口；8 条曲线全部载入日志可见。
- 注：联调时 VTS 未运行（8001 关闭），真实注入待开启后复验；引擎带自动重连。

## 0.2.1 (2026-11-22)

**第一批 AIRI 数值移植**（依据 `AIRI_Live2D_组件审计.md` 的评估结论）。
只搬纯数值算法层，不动渲染/模型层；全部改动可通过 GUI 关闭或回退。

### 1) focus-bias：鼠标跟随由头/身/眼分担
逐行复刻 `stage-ui-live2d/src/composables/live2d/focus-bias.ts`：
- `live2DPoseAngleDegrees = {head:30, body:10}` → `body_to_head = 1/3`
- `defaultLive2DFocusBiasOptions`：`head_gain .55` / `body_gain .15` / `follow_s .12`
- `applyLive2DFocusBias()`：头与身各转向目标的一部分，**眼睛补足剩余**使视线落在目标上，
  生成动作继续围绕视线播放（与现有「跟随是叠加层」架构完全吻合）
- `createLive2DFocusBias()`：**目标消失时保持最后值**，不先甩回中心
- VTS 无独立眼球参数，眼睛补足量通过 `eye_compensation` 映射到额外头部角度
- **双路径兼容**：`focus.enabled=False` 完全回到 0.2.0 的分配方式；
  `build_pose(..., focus_bias=None)` 时旧调用（selftest / 诊断）行为不变
- GUI：「鼠标跟随 → ⑤ AIRI 焦点偏置」卡片，6 个参数实时可调

### 2) eye-motions：非均匀扫视/动作间隔
复刻 `stage-ui-live2d/src/utils/eye-motions.ts` 的 `EYE_SACCADE_INT_STEP=400` 与
累积概率表 `[.075,.11,.125,.14,.125,.05,.04,.03,.02,1]`：
- 新增 `airi_saccade_interval()` / `random_interval(min,max,mode)`
- 概率形状保留（**长尾**：最后 10% 区间约 28.5% 概率，均匀仅 10%），
  区间线性映射到用户配置的 `gesture_min_ms/max_ms`
- `idle.interval_mode`：`airi`（默认）/ `uniform`；GUI「播放策略 → 随机间隔分布」

### 3) AIRI Emotion → 9 种表情动作
复刻 `constants/emotions.ts` 的 9 种情绪（happy / sad / angry / think / surprise /
question / neutral / curious / awkward），用 18 个 VTS tracking 参数做行为级近似：
`MouthSmile` / `MouthX` / `MouthOpen` / `BrowLeftY` / `BrowRightY` /
`EyeOpenLeft/Right` / `CheekPuff` / `FaceAngleY` / `FaceAngleZ`。
动作池 **14 → 23**（14 动作 + 9 表情），全部受 `cubism_fade_weight` 包络。

### 4) 控制策略：按标签批量启停
对应 `controls/policy.ts`：`ACTION_CATALOG` 新增 `tag`（motion / expression），
`all_actions(enabled, tag=...)` 按标签批量开关；
GUI 动作池工具栏新增「启用表情组 / 停用表情组」。

### 验证
- `selftest.py` 新增第 8 节 18 项：focus 常量、头/身分担与视线闭合、
  目标保持、AIRI 概率长尾、9 种表情参数与包络、标签齐备、focus 双路径差异。全部通过。
- 离线极端扫描（4 个屏幕角落 × 300 帧）：所有参数仍在 VTS 范围内，
  `|FaceAngleY|` 受 18° 安全限幅。
- GUI 启动正常、零控制台窗口；新增下拉与按钮渲染正常。
- 注：本次联调时 VTS 未运行（8001 关闭），真实 VTS 注入待开启后复验；
  引擎已带自动重连（每 2 秒重试）。

> 同时把上一轮调研产物 `AIRI_Live2D_组件审计.md` 纳入版本库。

## 0.2.0 (2026-11-22)

**全屏游戏 · 加速度跟随**：解决全屏游戏把光标锁在屏幕中心导致鼠标跟随失效的问题。

### 问题
全屏游戏（尤其 FPS）普遍调用 `ClipCursor` 把光标限制到屏幕中心、并每帧
`SetCursorPos` warp 回去。`GetCursorPos` 与 `WM_MOUSEMOVE` 拿到的都是**绝对坐标**，
因此恒定不变，位置跟随完全失效。

### 输入采集：Raw Input（相对位移 / 加速度）
- 实测 `WH_MOUSE_LL` 低级钩子的 `MSLLHOOKSTRUCT.pt` 同样是屏幕绝对坐标，
  warp 回中后信号被抵消，不能解决问题。
- 改用 `RegisterRawInputDevices`（`RIDEV_INPUTSINK` + 隐藏窗口消息循环），
  读取 `RAWMOUSE.lLastX/lLastY` —— 来自 HID 栈，**不受 SetCursorPos 影响**。
  实测注册成功，且在 `pythonw.exe` 无控制台启动下同样可用。
- 新增 `RawMouseSource`：后台线程累计 dx/dy，`poll()` 取出清零；
  `inject()` 供离线自测与诊断。

### 自动切换与检测
- `detect_fullscreen_window()`：前台窗口覆盖整块屏幕（排除桌面/资源管理器/
  Tk 窗口）；`detect_cursor_clip()`：`GetClipCursor` 矩形远小于屏幕 → 光标被锁定。
- `stuck_ms` 作为**确认延迟**：仅在已检测到全屏/锁定后累计，
  不再单独触发（否则普通桌面鼠标不动会被误判，实测已修复）。
- `game.mode`：`auto`（推荐）/ `position` 强制位置 / `accel` 强制加速度。
- `InputRouter` 用 `cubism_ease` 在两种模式间按 `switch_s` 平滑过渡，
  避免切换瞬间甩头；加速度模式下不因「位置静止」误判淡出跟随层。

### 加速度 → 模型控制
把 Raw Input 相对位移积分成**虚拟注视偏移**（`vx/vy`），按 `decay_s` 指数衰减回中：
快速甩动 → 模型朝该方向看，停手 → 缓慢回正；随机动作底盘始终照常播放。
可调参数：`sensitivity`（0.0035）、`speed_boost`（0.35，快速甩动增益）、
`decay_s`（0.90）、`max_offset`（1.0）、`switch_s`（0.50）。

### 独立子界面「全屏游戏」
应要求从「鼠标跟随」页的第 ⑤ 卡片拆成侧栏独立页面（新 `fullscreen` 矢量图标）：
- 运行状态：当前输入模式 / 权重、检测标志、Raw Input Δ、虚拟注视偏移（0.5s 刷新）
- ① 切换策略、② 加速度手感、原理说明
- 总览页同步增加「输入模式」「鼠标加速度 / Raw Input」两项实时数据
- `--page=game` 可直接打开

### 验证
- `selftest.py` 新增第 7 节（8 项）：强制加速度/位置、自动模式不误判、
  检测到光标锁定后切换、光标锁定中心时模型仍被驱动、虚拟偏移衰减回中。全部通过。
- 真实环境：模拟 `ClipCursor` 80×80 中心锁定 → 检测 True，释放 → False；
  Raw Input 注册 ok=True；`pythonw.exe` 隐藏启动 60fps、零控制台窗口。
- 修正：配置里 `game.mode` 曾被误存为 `position`，已恢复默认 `auto`。

## 0.1.3 (2026-11-22)

无黑框启动 + 待机动作平滑度 + 动作抽搐修复 + Y 轴拉长修复。

### 修复：模型沿 Y 轴偶发拉长（根因是 Param* 越界外插）
逐参数注入实测发现 VTS 的 tracking→`Param*` 映射会**放大**数值：

| 注入 `FaceAngleY` | 模型 `ParamAngleY`（设计范围 **±30**） |
|---|---|
| 20 | 30.0（顶格） |
| 25 | 37.5（超 25%） |
| 30 | **45.0（超 50%）** |

即增益 **1.5×**。而插件原先按 VTS tracking 参数范围 ±30 做 clamp；
鼠标跟随层（含 `eye_lead`）＋ MAGIC 曲线层 ＋ 呼吸 ＋ 随机动作叠加后，
`FaceAngleY` 偶尔冲到 30 → 模型 `ParamAngleY` 越界 → Live2D 网格外插
→ 表现为**模型沿 Y 轴莫名拉长**。「偶发性」正来自多图层叠加的峰值时刻。
另实测 `FaceAngleZ` 增益 1.2×（注入 30 → `ParamAngleZ` 36，同样超出 ±30），
`FacePositionY=15` 会误触发 `ParamMouthOpenY=0.627`（莫名张嘴）。

修复：新增 `safe` 配置段（默认开启），在姿态合成末尾按**模型设计范围反推**
做二次限幅，可 GUI 调节（换模型时增益不同）：

| 项 | 默认 | 依据 |
|---|---|---|
| `face_angle_y` | 18° | `ParamAngleY` ±30 / 1.5 = 20，取 18 留 10% 余量 |
| `face_angle_z` | 25° | `ParamAngleZ` ±30 / 1.2 = 25 |
| `body_angle` | 8° | `ParamBodyAngle*` 设计范围 ±10，留余量 |
| `face_position_y` | 10 | 超过 10 会联动 `ParamMouthOpenY` |

实测注入修复后的最大 `FaceAngleY=18` → `ParamAngleY=27.00`（安全）；
旧值 30 → 45.00（越界）。`selftest.py` 第 6 节覆盖极端叠加扫描。

### 启动器（无 cmd 命令行窗口）
- 之前 `run.bat` 用 `python.exe`（控制台子系统），双击时会一直挂一个黑色
  cmd 窗口刷屏输出引擎日志。
- 新增 `run.vbs`：`WScript.Shell.Run` 以窗口模式 `0`（隐藏）启动
  **`pythonw.exe`**（GUI 子系统，本身不创建控制台），不等待返回。
- 新增 `VTS Plugin.lnk` 快捷方式，直接指向 `wscript.exe run.vbs`，
  双击**完全没有任何控制台窗口**。
- `run.bat` 改为纯桥接：`start "" wscript.exe "%~dp0run.vbs"` 后立即退出，
  保留兼容入口但不再有常驻黑窗口。
- `pythonw.exe` 下 `sys.stdout/stderr` 可能为 `None`，已在 `main.py` 补空写入器，
  避免 pyvts 等第三方库内部 `print` 抛异常；引擎日志同时落盘到
  `C:\dsh-work\airi-py\vts_engine.log`，GUI「运行日志」页仍可实时查看。

### 新增：待机动作平滑度
- 配置项 `idle.action_fade_ms`，默认 **600ms**（较大值），范围 0–3000ms，
  在「待机动作 → 播放策略」卡片顶部以滑块实时调节。
- 「播放策略」卡片移到动作池上方，新滑块默认可见；交叉淡化输入框换行避免裁切。

### 修复：待机动作进入/结束抽搐（参考 AIRI 的 Cubism 实现）
从 AIRI 包内 `cubism4.es-BXVaNLXG.js` 提取权威实现：

```js
// ACubismMotion.updateParameters
fadeIn  = CubismMath.getEasingSine((t - tFadeInStart) / _fadeInSeconds)
fadeOut = CubismMath.getEasingSine((tEnd - t) / _fadeOutSeconds)
fadeWeight = weight * fadeIn * fadeOut

// CubismMath.getEasingSine(x) = 0.5 - 0.5 * cos(pi * x)
```

旧实现的 4 个抽搐来源：
1. `airi-idle-calm` / `airi-speaking-excited` 两个 MAGIC 曲线片段**完全没有包络**，
   随机起点使进入瞬间姿态直接跳到任意值；
2. 动作结束时 `self.active = None` **硬切**，没有淡出；
3. `smooth_env(t) = sin(pi*t)^0.85` 在 t=0 处导数极大；
4. 旧动作交叉淡化用**线性** `w = left/total`，端点导数不为 0。

修复方式：
- 新增 `cubism_ease()` 与 `cubism_fade_weight()`，逐行复刻上述公式；
  **淡出在结束前 `action_fade_ms` 就开始**，动作结束时权重已为 0，不再硬切。
- `gesture_pose()` 改为只输出动作**形态**（波形 / 表情常量），
  起止包络统一由 `IdleEngine` 施加 `fadeWeight`，避免双重衰减。
- 交叉淡化改用 `cubism_ease(left/total)`，端点导数为 0。
- `blink_env()` 的闭眼/睁眼段也改用 easeSine，消除折角。

### 验证
- `selftest.py` 新增第 5 节（10 项，动作淡入淡出）与第 6 节（7 项，安全限幅）：
  进出权重为 0、easeSine 斜率上界、端点导数≈0、14 个动作进入均从 0 起、
  平滑度可调、淡出提前开始、极端叠加后各参数不越界。全部通过。
- 真实 VTS 实测：注入修复后最大 `FaceAngleY=18` → `ParamAngleY=27.00`（≤30）。
- 实测 `wscript run.vbs` / `VTS Plugin.lnk`：GUI 窗口出现，无 cmd/conhost 控制台窗口，60fps 正常。

## 0.1.2 (2026-11-22)

启动修复补丁。引擎与界面代码未改动。

### 修复
- **`run.bat` 双击无法启动应用**。根因：bat 为 UTF-8 无 BOM、纯 LF 换行且含中文，
  而系统控制台代码页为 936（GBK）；cmd.exe 解析 `if not exist ... (` 多行块与
  `echo` 行时错位，实际报出 `'PY" (' is not recognized`、
  `'程序已退出。' is not recognized` 等命令解析错误，Python 从未被执行。
- 修复方式：
  - 内容改为**纯 ASCII**、换行改为 **CRLF**，去掉 `chcp 65001`；
  - 用 `pushd "%~dp0"` 切换到脚本目录，再以相对路径 `gui.py` 启动，
    彻底绕开中文路径在 cmd 中的传参问题；
  - 增加 Python 缺失提示、退出码回显与 `pause`，出错时窗口不再一闪而过。
- 实测：`cmd /c run.bat` 成功拉起原生 GUI，VTS 认证成功、60fps、动作随机触发。

## 0.1.1 (2026-11-22)

界面美化版，重点重做**图标**与**滑动条**；视觉规格参考本机
`C:\dsh-work\AI-Image-Workbench`（`theme.css` / `shell.css` / `components.css` /
`web/js/ui/sidebar.js` / `web/js/pages/about.js`）。

### 图标
- 侧栏 Unicode 字符图标全部替换为 **Canvas 自绘线性矢量图标**：
  24×24 viewBox、`fill=none`、`stroke-width 1.8`、圆角端点（对齐工作台 `.nav-item svg` 规格）。
- 新增图标：总览（四宫格）、鼠标跟随（指针）、待机动作（双星）、
  基础设置（滑杆）、运行日志（列表）、关于（信息）、
  黑夜 / 白天（月亮 / 太阳）、侧栏收起 / 展开（chevron）。
- 图标随主题、选中态变色：普通项灰色，选中项粉色高亮。

### 滑动条
- 原生 `tk.Scale` 全部替换为自绘 **ModernSlider**：
  3px 圆角细轨道（对齐工作台 `.slider-row input[type=range]`）、
  蓝色已填充段、14px 圆形 thumb 带白心、hover 放大；
  支持点击跳转、拖动、分辨率量化，数值右对齐显示。
- 覆盖设置页滑块（进出平滑度 / 曲线与动作保留 / 叠加层强度 / 曲线强度等）
  与动作池权重滑块。

### 其它
- 开关按工作台 `.toggle` 规格微调为 38×20、16px 白色圆点、位移 18px。
- 默认窗口放大到 1440×880；动作表列宽压缩、「跟随叠加层强度」换行，
  消除右侧内容被裁切；来源标签列加宽以完整显示文字。
- 新增 `--page=` 启动参数，可直接打开指定页面（如 `python gui.py --page=idle`）。
- 引擎与功能逻辑未改动，0.1.0 的行为全部保留。

## 0.1.0 (2026-11-22)

首个本地版本。原生桌面 GUI 版，从 Web UI 重构而来。

### 新增
- **独立原生桌面界面** `gui.py`（tkinter）：深色侧栏 + 分组导航 + 卡片式设置页，
  参考「AI 图片工作台 · 基础设置」版式；含黑夜模式、侧栏收起、运行日志。
  彻底移除 Web UI / HTTP 服务 / 浏览器依赖，界面与引擎同进程共享 `AppState`，设置实时生效。
- **鼠标跟随改为叠加层**：随机动作底盘（AIRI MAGIC 曲线 + 呼吸 + 眨眼 +
  14 个加权随机动作）始终播放，鼠标跟随以 `follow_weight` 叠加其上，不再是互斥状态。
- **进入 / 退出跟随的平滑度可调**：`blend.enter_s`（默认 0.85s）、
  `blend.exit_s`（默认 1.40s），按精确时长淡入淡出并经 smoothstep 柔化；
  另可配置跟随时曲线 / 动作保留比例与叠加层强度。
- **次级页面 1 · 鼠标跟随**：X / Y 轴翻转、X / Y 轴输出上下限、
  灵敏度、输出强度、跟随平滑、头眼跟随比、身体联动、静止回落时间。
- **次级页面 2 · 待机动作**：14 个 AIRI 复刻动作的开关 / 权重 / 时长 / 试播，
  播放策略（加权 / 等权 / 顺序、间隔、交叉淡化），MAGIC 曲线档位 / 强度 / 速度。
- **总览页**：连接状态、注入帧率、跟随叠加权重、当前动作、实时坐标 / 角度、
  累计帧数，以及启动 / 暂停 / 重连 / 保存控制。
- 基础设置、运行日志、关于三个辅助页面；离线自测 `selftest.py`。

### 数据
- `airi_motions.json`：从 AIRI `use-live2d-motion-magic` 提取的
  `idle-calm`(64.5s/1871帧) 与 `speaking-excited`(60.8s/1358帧) 关键帧，
  20Hz 重采样共 2505 帧。

### 技术要点
- VTS Public API（WebSocket 127.0.0.1:8001），注入 18 个内置 tracking 参数
  （插件不能直写 `Param*`）；fire-and-forget 发送 + 后台接收器丢弃回包，实测稳定 60fps。
- 鼠标坐标用 Windows `GetCursorPos` 主动轮询（pynput 事件监听在本机收不到事件）。
- 配置与 token 存于 `C:\dsh-work\airi-py\`（D 盘对低完整性进程只读）。
- 全部为本地数值计算，不消耗任何后台模型 token。

### 验证
- `selftest.py` 离线自测全部通过（叠加语义、平滑时长 0.85/1.42s 及可调性、
  X/Y 翻转与上下限、18 参数范围）。
- GUI 实跑：认证成功、60fps、发/收 ≈1:1、动作随机触发、模型表现正常。
