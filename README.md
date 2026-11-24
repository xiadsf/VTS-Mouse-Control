# VTS 无面捕插件

> **版本 0.3.5**（2026-11-24）· 更新记录见 [CHANGELOG.md](CHANGELOG.md)
>
> 0.3.5 引擎**按配置版本号缓存快照**（不再每帧深拷贝整棵配置树），
> 「关于」页新增当前模型 / 参数数 / 热键数 / 表情数，换模型排查更直接。
> 0.3.4 补齐两个一直没写入的通道（`FacePositionZ` 透视、`TongueOut` 吐舌，
> 后者默认关闭），并新增 **`--calibrate` 安全限幅标定向导**（写回前自动备份配置）。
> 0.3.3 统一两种跟随模式的**原点**（`follow.center_mode`：屏幕中心 / 切入游戏时的位置 / 手动）
> 并新增中心**死区**，位置 ↔ 加速度切换不再「先飘一下」。
> 0.3.2 动作池**分层互斥**（`layer`：curve / body / face / blink / emotion）
> 并把交叉淡化数量上限设为 `idle.max_fading`（默认 1），短动作不再堆叠糊成一团。
> 0.3.1 常驻曲线支持**分段随机**（`idle.curve_loop_mode=segment`）：
> 每次随机播 8–20 秒、段间交叉淡化，不再每 64.5 秒一模一样地循环一次。
> 0.3.0 **模型自带表情 / 热键通道**（R2）：情绪不再只能用 18 个 tracking 参数硬凑，
> 可直接触发模型作者的 `.exp3.json`（`ExpressionActivationRequest`）或热键；
> 默认仍是「参数近似」，切换后在动作结束时自动释放。
> 0.2.11 新增 `--scope` **分层可视化**：不连 VTS，打印 curve / gesture / breath /
> blink / beat / follow 各层对头部角的瞬时贡献，用于判断「是谁在动」。
> 0.2.10 **加速度模式停手后能真正淡出**（R6）：新增 `game.input_intent_release`，
> 用 Raw Input 位移累计判断「是否在操作」，不再恒视为在跟随；默认关闭 = 0.2.9 行为。
> 0.2.9 补上 AIRI 的「装配图」而不是再加零件：**跟随优先的合成仲裁**（R1）+
> **视线锁定**（R3）。待机曲线不再顶满限幅把鼠标挤掉，跟随时「看哪里」由鼠标决定；
> 差距分析与后续计划见 [AIRI复刻差距与改进计划_交接文档.md](AIRI复刻差距与改进计划_交接文档.md)。
> 0.2.8 动作池按 AIRI 来源分组、组头可折叠；0.2.7 界面打磨：字重收敛、间距回到 4px 网格、图标统一、磁贴只放数字；
> 0.2.6 **加速度输出强度拆成 X / Y 两个**（game.gain_x / gain_y），
> 旧配置的 game.output_gain 会自动迁移；0.2.5 加速度模式新增**独立的 X / Y 输出上下限**
> （game.x_min/x_max/y_min/y_max、game.output_gain），与位置模式互不影响。
> 0.2.4 修复 **强制 / 自动加速度模式没有跟随**：Raw Input 的隐藏窗口原先建在引擎线程、
> 消息泵却在另一线程，Windows 不会把 `WM_INPUT` 投递过去，导致输入恒为 0。
> 0.2.3 **重做设置界面视觉**：设计令牌直接取自本机 `AI-Image-Workbench` 1.7.x
> （黑白灰极简、圆角卡片、药丸开关、自绘下拉框与悬浮滚动条），亮/暗双主题；
> 功能与配置键完全不变。0.2.2 完成**第二批 AIRI 数值移植**：弹簧跟随、
> 4 种节拍风格、MAGIC 离线 VAR 扩样（6 条新曲线）。0.2.1 完成第一批：
> focus-bias 头/身/眼分担、eye-motions 非均匀间隔、9 种 AIRI 情绪表情，
> 详见 [AIRI_Live2D_组件审计.md](AIRI_Live2D_组件审计.md)。0.2.0 新增
> **全屏游戏 · 加速度跟随**（Raw Input 相对位移）。

用**鼠标**驱动 VTube Studio 里的 Live2D 模型，无需面部捕捉；待机动作从 **AIRI** 复刻；前端是**独立的原生桌面窗口**（tkinter），**不使用 Web UI / 浏览器 / HTTP**。全部本地数值计算，不消耗任何后台模型 token。

## 核心设计

| 概念 | 说明 |
|---|---|
| **随机动作是底盘** | AIRI MAGIC 曲线、呼吸、眨眼、**25 个**加权随机动作（16 动作 + 9 情绪表情，其中「俏皮吐舌」默认关闭）**始终播放** |
| **鼠标跟随是叠加层** | 鼠标跟随不是与待机互斥的独立状态，而是叠加在底盘之上的一层：`姿态 = 随机动作底盘 + follow_weight × 鼠标跟随` |
| **头/身/眼分担**（0.2.1） | 复刻 AIRI `focus-bias.ts`：头部转 55%、身体 15%、眼睛补足剩余使视线落在目标上；`focus.enabled=False` 可回到旧分配 |
| **进出平滑度可调** | `follow_weight` 用可配置的时长淡入 / 淡出（再经 smoothstep），默认 **进入 0.85s / 退出 1.40s**（较大值，过渡明显柔和）；总览页实时显示当前权重 |
| **全屏游戏自动切换**（0.2.0） | 全屏游戏把光标锁在屏幕中心 → 绝对坐标失效 → 自动切换为 **Raw Input 相对位移（加速度）** 驱动；退出游戏平滑切回位置模式。侧栏有独立「全屏游戏」子界面，详见 [第三节](#三gui-页面参考ai-图片工作台--基础设置版式) |
| **弹簧 / 节拍 / VAR 扩样**（0.2.2） | 可选二阶弹簧跟随（AIRI `motion-control-spring`）、4 种节拍风格（`beat-sync`，按 BPM 定时脉冲）、VAR(2) 残差重采样离线生成 6 条新 MAGIC 曲线；三项默认关闭或保持原行为 |
| **合成仲裁 · 跟随优先**（0.2.9） | 底盘头部与跟随层不再纯相加：跟随先占位，底盘头部只在剩余余量内叠加（`idle.curve_follow_suppress` 先让权）。VTS 只有注入没有 weight，这一步等价于 AIRI motion-control 的 owner/priority |
| **视线锁定**（0.2.9） | 复刻 AIRI `view-target.ts`：跟随时把底盘头部的残余摆动从最终角度里抵消（`focus.view_target_counter`），视线落在鼠标方向；歪头与身体律动保留 |

> ⚠️ **VTS API 限制（实测）**：插件不能直接写 Live2D `Param*`（会返回 `errorID 453`），只能注入 VTS 内置 tracking 参数，由模型自带映射表转成 `Param*`。本插件注入 18 个实测可用参数。

---

## 一、前置条件

1. **VTube Studio 已启动并开启 API**：设置（齿轮）→ **API** → 勾选「Enable API」，端口默认 **8001**。首次连接时 VTS 弹授权窗口，点「允许」。
2. **带 tkinter 的 Python**：本机为 `C:\Users\xiadsf\AppData\Local\Programs\Python\Python314\python.exe`（3.14）。
   > 便携版 `C:\dsh-work\ComfyUI_portable\python_embeded\python.exe` **不含 tkinter**，不能启动桌面界面，但仍可跑 `--headless` 引擎。
3. **依赖**：仅 `pyvts`（已装在 `C:\dsh-work\airi-py\pylibs`，自动加入 `sys.path`）。鼠标坐标用 Windows `GetCursorPos`（ctypes 内置），不需要 pynput。
   换解释器时 `cv2` 可能为别的版本编译；`main.py` 会自动 stub 掉它（pyvts 只在读取插件图标时用到）。

---

## 二、运行

**推荐：双击 `VTS Plugin.lnk`**（或 `run.vbs`）—— 以 `pythonw.exe` 隐藏启动，
**完全没有 cmd / conhost 黑色命令行窗口**。

| 入口 | 效果 |
|---|---|
| `VTS Plugin.lnk` / `run.vbs` | ✅ 无黑框，推荐 |
| `run.bat` | 兼容入口；`start` 后立即退出，无常驻黑窗口 |
| `python.exe gui.py` | 调试用，会挂一个控制台刷屏日志 |

```bat
:: 调试 / 手动启动
"C:\Users\xiadsf\AppData\Local\Programs\Python\Python314\python.exe" -B "D:\vts_无面捕插件\gui.py"
```

> 无黑框启动时引擎日志不显示在控制台，改为落盘到
> `C:\dsh-work\airi-py\vts_engine.log`；GUI 内「运行日志」页仍可实时查看全部输出。
> 启动器里的 Python 路径写在 `run.vbs` 顶部 `PYW`，换机器时改这一行即可。

其它命令（用任一 Python 均可）：

```bat
...\python.exe gui.py --page=idle     :: 启动后直接打开「待机动作」页
...\python.exe main.py --headless     :: 无窗口，仅跑引擎（控制台）
...\python.exe main.py --list-params  :: 列出 18 个 tracking 参数及 VTS 范围
...\python.exe main.py --diag         :: 推 6 秒平滑正弦，肉眼自检模型是否顺滑
...\python.exe selftest.py            :: 离线自测（不连 VTS，验证叠加语义与平滑度）
```

`--page=` 可选值：`overview` / `follow` / `idle` / `game` / `basic` / `log` / `about`。

**架构**：`gui.py` 是唯一前端入口 —— tkinter 主线程画界面，后台线程跑 `main.py` 的 asyncio 引擎，两者共享同一个 `AppState`，设置**实时生效**，无需重启、无需 HTTP / 浏览器 / IPC。

---

## 三、GUI 页面（视觉规格对齐「AI 图片工作台」1.7.x）

界面为**纯 tkinter 自绘**，不引入新依赖：黑白灰极简配色、抗锯齿圆角卡片
（圆角逐像素合成到 `PhotoImage`）、药丸开关、圆角输入框与下拉框、
细悬浮滚动条、圆角浮层 Toast、暗色标题栏；亮/暗主题一键切换，
侧栏可收起为图标栏。设计令牌（色值、圆角、尺寸）取自工作台的
`web/css/theme.css` 与 `components.css`，原生 `ttk.Combobox` /
`ttk.Scrollbar` 已全部替换为自绘控件。

### 总览
连接状态、注入帧率、**跟随叠加权重**、当前动作、实时坐标与输出角度、累计帧数、运行时长；快捷开关；启动/暂停注入、重新连接 VTS、保存设置。

### 次级页面 1 · 鼠标跟随
- **① 进入 / 退出平滑度**（本版核心）
  - `blend.enter_s` 淡入时长（秒），默认 **0.85**，范围 0.05–4.0
  - `blend.exit_s` 淡出时长（秒），默认 **1.40**，范围 0.05–4.0
  - `curve_while_follow` 跟随时 MAGIC 曲线保留（0.85）、`action_while_follow` 随机动作保留（0.70）、`follow_gain` 叠加层强度（1.00）
  - 数值越大越柔和；默认已给较大值。改小即变快，自测实测 0.20s vs 0.85s。
- **② 轴向翻转**：`flip_x` / `flip_y`、Z 轴倾斜联动
- **③ X / Y 轴上下限**：`x_min/x_max/y_min/y_max`（度），归一化鼠标 `[-1,1]` 线性映射到该区间；不对称上下限可加固定偏置
- **④ 手感**：灵敏度、输出强度、平滑系数、头/眼跟随比（AIRI 0.57）、眼球引导、身体联动、静止回落时间
- **⑤ AIRI 焦点偏置**（0.2.1）：`focus.enabled` 开关与 `head_gain .55` / `body_gain .15` /
  `body_to_head 1/3` / `follow_s .12` / `eye_compensation` 调节；关闭即回到 0.2.0 分配。
  **视线锁定**（0.2.9）：`focus.view_target` 开关 + `view_target_counter`（0.85，1.0 = 完全锁定，
  0 = 0.2.8 行为）。VTS 没有独立眼球参数，抵消量落在 `FaceAngleX/Y` 上，语义与 AIRI 等价
- **⑥ AIRI 弹簧跟随**（0.2.2）：`spring.enabled` 开关 + `follow`（刚度）/ `inertia`（惯性）。
  `k=30+follow×190`、`m=.75+inertia×2.25`、`c=2(1−.75×inertia)√(km)`，子步 ≤1/120s；
  关闭即回到指数平滑

### 次级页面 2 · 待机动作
**25 个**动作按 AIRI 来源分成**动作**（16）与**情绪**（9）两组，组头可折叠并显示
「已启用 / 总数」；每个动作有开关 / 权重 / 时长 / **试播**；播放策略（待机动作平滑度、加权 / 等权 / 顺序、
**随机间隔分布**、动作间隔、交叉淡化）；MAGIC 曲线 8 档与强度 / 速度；
**AIRI 节拍同步**（4 种风格 / BPM / 强度 / 自动切换，默认关闭）。
工具栏可按标签批量启停「表情组」。

**跟随让权**（`idle.curve_follow_suppress`，默认 **0.6**）：跟随时底盘头部角度只保留
`1 − 0.6 × 跟随强度`（即 40%），嘴、眼开合、身体、位移照常播放 —— 模型被跟随时不会变「死」。
0 = 不让权（0.2.8 行为）。

**随机间隔分布**（`idle.interval_mode`，默认 `airi`）复刻
`stage-ui-live2d/src/utils/eye-motions.ts` 的累积概率表：间隔呈长尾分布
（最后 10% 区间约 28.5% 概率，均匀仅 10%），比 `uniform` 更拟人；
区间仍受 `gesture_min_ms/max_ms` 约束。

**待机动作平滑度**（`idle.action_fade_ms`，默认 **600ms**）控制每个动作淡入淡出的
时长，数值越大越柔和。实现逐行复刻 AIRI 内 Cubism 的 `ACubismMotion`：
`fadeWeight = fadeIn × fadeOut`，两者都是 `CubismMath.getEasingSine(x) = 0.5 − 0.5cos(πx)`；
淡出在动作结束前就启动，因此动作结束时权重已归零，不会硬切抽搐。
详见 [CHANGELOG.md](CHANGELOG.md) 的 0.1.3 节。

动作来源：`use-live2d-motion-magic` 的 MAGIC 数据集、`gaze.ts`（400–2200ms、±0.4、`exp(-10·dt)`）、Cubism `EyeBlink` / `CubismBreath`、AIRI 头骨限制常量（`HEAD_YAW_LIMIT .2` / `HEAD_PITCH_LIMIT .12`）。

### 表情通道（0.3.0）

VTS 除了注入 tracking 参数，还允许插件触发**模型自带**的热键与 `.exp3.json` 表情。
0.3.0 起「待机动作」页有「表情通道」卡片：

| 通道 | 行为 |
|---|---|
| 参数近似（默认） | 与 0.2.9 完全一致：用 `MouthSmile` / `Brow*` / `EyeOpen*` 表达 9 种情绪 |
| 模型自带表情 | 触发 `ExpressionActivationRequest`（`data.active` + `data.expressionFile`），动作结束时发 `active=false` |
| 模型热键 | 触发 `HotkeyTriggerRequest`（`ToggleExpression` 语义，再次触发即关闭） |

先点「从 VTS 读取表情 / 热键」，再把 9 个情绪映射到具体条目；**没映射的情绪自动回落到
参数近似**，所以可以只映射一两个试试。原生通道播放时该情绪不再写嘴 / 眉参数（避免写两遍）。
请求失败（模型没这个表情、返回 `errorID`）会自动整体回落到参数近似并写日志。

实测（xiunvshaonv，22 个表达式 / 20 个热键）：激活与关闭均 `errorID=None`，
热键切换语义正确。**停止引擎时会把正在播放的表情释放掉**，不会留在模型上。

### 次级页面 3 · 全屏游戏（0.2.0）

独立子界面，解决**全屏游戏把光标锁在屏幕中心导致位置跟随失效**的问题。

| 卡片 | 内容 |
|---|---|
| 运行状态 | 当前输入模式、模式权重、检测到的状态（前台全屏 / 光标锁定 / 位置静止）、Raw Input 位移 Δ、虚拟注视偏移 |
| ① 切换策略 | 自动切换开关、输入模式（自动 / 强制位置 / 强制加速度）、切换平滑时长、锁定判定时间、两个检测开关 |
| ② 加速度手感 | 灵敏度、快速甩动增益、回中时间常数、最大偏转（归一化上限）；**停手后淡出**（0.2.10）：判定窗口 / 判定阈值 |
| ③ 加速度输出 | X / Y 轴上下限（度）、X / Y 各自的输出强度（0–2）；位置模式不受影响 |
| ④ 原理说明 | 为什么绝对坐标失效、Raw Input 为什么不受影响、检测条件与降级说明 |

**停手后淡出**（`game.input_intent_release`，默认关闭）：0.2.9 及以前加速度模式
只要模式权重 > 0.05 就恒视为「在跟随」，于是 `follow_weight` 永远停在 1.0、
`blend.exit_s` 永不生效、`curve_while_follow` / `action_while_follow` 长期被压低。
开启后改为**位移累计**判定（窗口 `input_intent_window_ms` 默认 100ms、
阈值 `input_intent_threshold` 默认 6 counts）：停手约 `exit_s` 秒后跟随平滑淡出，
待机动作恢复满强度。判定只看位移累计而非事件数 —— 噪声下事件数可能恒 >0。

默认 `game.mode = auto`：检测到「前台窗口覆盖整屏」/「`ClipCursor` 把光标限制到小区域」/
「位置连续 `stuck_ms` 不变」任一条件即切换到加速度模式，退出游戏后按 `switch_s` 平滑切回。
三种检测相互独立，可分别关闭；诊断时可强制某一模式。

加速度模式最终输出的角度由 `game.x_min/x_max/y_min/y_max`（度）与
`game.gain_x/gain_y` 决定，并按模式权重与「鼠标跟随」页的位置上下限插值；
`follow.sensitivity` / 位置上下限只作用于位置模式。`game.max_offset` 仍是映射前的
归一化上限（0.1–1.5），两者是「先限幅、后定量程」的关系。

> 0.2.4 修复：隐藏窗口原先在引擎线程创建、消息泵在另一个线程，`WM_INPUT` 不会被
> 投递，强制/自动加速度模式因此恒定零输入（模型不动）。现在窗口与消息泵同线程，
> `selftest.py` 第 10 节做回归；`RawMouseSource.stop()` 会在引擎重连时回收线程。
> 加速度模式是「甩动 → 朝该方向看 → 按 `decay_s` 回中」的相对语义，
> 桌面日常建议用「自动」或「强制位置」。

### 基础设置 / 运行日志 / 关于
VTS 主机端口、帧率、启动行为、AIRI 微动作底层参数、**模型安全限幅**、
注入参数表（只读）、实时日志。

**模型安全限幅**（`safe` 段，默认开启）用于防止模型沿 Y 轴被拉长：
VTS 会把 tracking 参数放大后映射到模型 `Param*`（本机实测
`FaceAngleY ×1.5 → ParamAngleY`，而 `ParamAngleY` 设计范围仅 ±30）。
原先按 VTS 参数上限 ±30 clamp，多层叠加冲到 30 时模型参数会到 45，
Live2D 网格外插 → 拉长。现按模型设计范围反推二次限幅：
`face_angle_y=18` / `face_angle_z=25` / `body_angle=8` / `face_position_y=10`。
**换模型后如仍出现拉长或莫名张嘴，把这几项调小即可**（不同模型增益不同）。

---

## 四、注入参数表（实测 VTS 范围）

| VTS tracking 参数 | 用途 | 范围 |
|---|---|---|
| `FaceAngleX/Y` | 头部左右 / 上下 → `ParamAngleX/Y` | ±30 度 |
| `FaceAngleZ` | 歪头 → `ParamAngleZ` | ±90 度 |
| `FacePositionX/Y/Z` | 面部位置偏移 | ±15 / ±15 / ±10 |
| `BodyAngleX/Y/Z` | 身体摆动 → `ParamBodyAngle*` | ±50 |
| `EyeOpenLeft/Right` | 眨眼 → `ParamEyeLOpen/ROpen` | 0~1（**0.52 ≈ 完全睁开**，本机标定） |
| `MouthOpen` / `MouthSmile` / `MouthX` | 张嘴 / 嘴角 | 0~1 / 0~1 / ±1 |
| `BrowLeftY/RightY` | 眉毛 | 0~1 |
| `CheekPuff` / `TongueOut` | 鼓腮 / 吐舌 | 0~1 |

换模型后若眼睛一直闭着 / 瞪大，在「基础设置 → 眼睛默认开合值」微调。

---

## 五、工作原理

```
每帧 60Hz:
  GetCursorPos 主动轮询光标 → 归一化 + flip_x/flip_y + 灵敏度
        │
        ▼
  GazeController（眼睛快 / 头部慢，head_follow_ratio = 0.57）
        │
        ├─ 底盘层（始终播放，不中断）
        │    AIRI MAGIC 曲线 60fps 插值 + 呼吸 + 随机眨眼
        │    + 加权随机动作池（14 个，带包络与交叉淡化）
        │    跟随时按 curve_while_follow / action_while_follow 略收敛
        │
        └─ 叠加层
             lin 映射到 [x_min,x_max]/[y_min,y_max] + 眼球引导 + 歪头 + 身体联动
             × follow_weight（FollowBlender 按 enter_s / exit_s 淡入淡出 + smoothstep）
        ▼
  18 个参数 clamp 到 VTS 范围 → InjectParameterDataRequest
        │  fire-and-forget 只发不收 + 后台接收器丢弃回包（避免 RTT 卡帧率）
        ▼
  VTS 内部映射表 → Live2D Param* → 模型
```

实测稳定 **60fps**，发送/接收帧 ≈1:1；总览页可实时查看。

---

## 六、文件与数据

| 文件 | 说明 |
|---|---|
| [gui.py](gui.py) | **独立原生桌面界面**（tkinter），唯一前端入口 |
| [main.py](main.py) | 引擎 + CLI（`--headless` / `--list-params` / `--diag`） |
| [airi_motions.json](airi_motions.json) | 从 AIRI 包提取的 MAGIC 关键帧（184 KB / 2505 帧 / 20Hz 重采样） |
| [airi_motions_var.json](airi_motions_var.json) | 0.2.2 用 VAR(2)+残差重采样离线生成的 6 条新曲线（196 KB） |
| [magic_gen.py](magic_gen.py) | VAR 扩样生成脚本（需 numpy，仅生成阶段用；纯 JSON 输出便于重定向落盘） |
| [run.vbs](run.vbs) / `VTS Plugin.lnk` | **无黑框启动器**（推荐） |
| [run.bat](run.bat) / [selftest.py](selftest.py) | 兼容启动入口 / 离线自测 |
| `vts_config.json` | GUI 保存的设置（实时生效） |
| `vts_token.txt` | VTS 授权 token，删掉即下次重新弹授权 |

> 配置与 token 存于 `C:\dsh-work\airi-py\`（GUI「基础设置」页显示实际路径）。本机 `D:\vts_无面捕插件` 对低完整性进程只读；程序会自动探测可写目录。

---

## 七、常见问题

- **连不上 / 8001 关闭**：VTS 没开 API 或端口不对，改「基础设置」后点「重新连接 VTS」。
- **窗口启动报 `No module named tkinter`**：用了便携版 Python，请改用系统 Python（见「前置条件」）。
- **左右 / 上下反了**：「鼠标跟随」页打开对应 X / Y 轴翻转。
- **进入 / 退出跟随太生硬或太迟钝**：调「① 进入/退出平滑度」的两个时长；越大越柔和、越小越干脆。
- **鼠标移动时模型完全不动**：检查「跟随叠加层强度」是否为 0、或「模型跟随上下限」是否设成了同一个值。
- **转头幅度太大 / 太小**：调 X/Y 上下限或输出强度。
- **待机动作太频繁 / 太安静**：调「播放策略」的动作间隔，或关掉不想要的动作。
- **模型偶发沿 Y 轴拉长 / 莫名张嘴**：`FaceAngleY` 等参数叠加后超出模型 `Param*` 设计范围。
  「基础设置 → 模型安全限幅」把「Y 轴角度上限」调小（默认 18°）即可；换模型后增益不同需重新标定。
- **双击出现黑色 cmd 窗口**：请改用 `VTS Plugin.lnk` 或 `run.vbs` 启动（见「二、运行」）。
- **设置界面里内容被裁**：已设置 DPI 感知并按物理像素布局；仍不够时可最大化窗口或使用窗口底部横向滚动条。

---

## 八、与 AIRI 的差异

AIRI 通过 `pixi-live2d-display` + Cubism SDK 直接操作 `Param*` 与 motion group；VTS 插件只能经由 tracking 参数间接驱动，也没有 motion group。因此本插件用「AIRI 原始 MAGIC 关键帧 + 复刻的 Cubism / gaze 子系统行为」经由 18 个参数注入逼近 AIRI 观感，属于**行为级复刻**，而非直接播放 `.motion3.json`。

0.2.9 起，AIRI 的**合成语义**也已补上：AIRI 的 motion-control 用 owner / weight / release
合成多个来源，本插件没有混合接口，就在自己的进程里做 —— 跟随层优先、底盘头部让权
（R1），再用视线锁定把残余摆动抵消掉（R3）。仍缺的两块写在
[AIRI复刻差距与改进计划_交接文档.md](AIRI复刻差距与改进计划_交接文档.md)：
R2（用 VTS 的 Hotkey / ExpressionActivation 走模型原生表情，而不是拿 18 个参数硬凑）、
R4（常驻曲线从 0 播到 64.5 秒再回 0，从不随机进入）。
