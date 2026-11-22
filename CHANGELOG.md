# 更新日志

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
