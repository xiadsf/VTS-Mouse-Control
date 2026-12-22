# Third-Party Notices & Open Source Attribution

本项目 **VTS 无面捕插件（VTS-Mouse-Control）** 基于 [MIT License](LICENSE) 开源发布（`Copyright (c) 2026 xiadsf`）。
本项目在算法移植、待机动作曲线数据及依赖中使用或参考了以下开源项目与组件，在此完整保留各上游项目的原始署名、版权归属声明及许可证信息。

---

## 1. Project AIRI (`moeru-ai/airi`)

- **项目地址**：https://github.com/moeru-ai/airi
- **上游作者 / 团队**：Neko Ayaka / Moeru AI Project AIRI Team (`airi@moeru.ai`, https://github.com/moeru-ai)
- **许可证**：MIT License
- **在本项目中的引用与衍生范围**：
  - `go/internal/motion/airi_motions.json`：提取自 AIRI (`@proj-airi/stage-ui-live2d` / `use-live2d-motion-magic`) 内置 MAGIC 关键帧数据集（`idle-calm`、`speaking-excited`）。
  - `go/internal/motion/airi_motions_var.json`：基于上述 AIRI 原始 MAGIC 数据集离线拟合 VAR(2) + 残差重采样生成的扩展曲线。
  - `go/internal/engine`、`go/internal/motion` 中的数值移植与行为参考：
    - 焦点偏置（`focus-bias.ts`）与视线锁定思路（`view-target.ts`）
    - 扫视非均匀间隔概率分布（`eye-motions.ts`）与凝视常量（`gaze.ts`）
    - 二阶弹簧跟随积分（`motion-control-spring.ts`）
    - 节拍律动曲线（`beat-sync.ts`）
    - 情绪体系与动作策略分组（`constants/emotions.ts`、`controls/policy.ts`）

### Original License Notice (Verbatim)

```text
MIT License

Copyright (c) 2024-PRESENT Neko Ayaka

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

---

## 2. Go 依赖（`go/go.mod`）

### 2.1 直接依赖

| 模块 | 版本 | 许可证 | 版权 / 说明 |
| --- | --- | --- | --- |
| `github.com/egoist/mygo` | v1.0.0-beta.12 | MIT | Copyright (c) 2026 MyGo contributors — 原生桌面界面与 Windows 安装包构建 |
| `github.com/coder/websocket` | v1.8.14 | ISC | Copyright (c) 2025 Coder — VTube Studio WebSocket 通信 |
| `golang.org/x/image` | v0.46.0 | BSD-3-Clause | Copyright 2009 The Go Authors |
| `golang.org/x/sys` | v0.50.0 | BSD-3-Clause | Copyright 2009 The Go Authors |

### 2.2 间接依赖（由上述模块引入）

| 模块 | 版本 | 许可证 | 版权 |
| --- | --- | --- | --- |
| `github.com/ProtonMail/go-crypto` | v1.4.1 | BSD-3-Clause | Copyright (c) 2009 The Go Authors |
| `github.com/cloudflare/circl` | v1.6.2 | BSD-3-Clause | Copyright (c) 2019 Cloudflare |
| `github.com/ebitengine/purego` | v0.11.1 | Apache-2.0 | — |
| `github.com/go-text/typesetting` | v0.3.5 | Unlicense OR BSD-3-Clause | — |
| `github.com/klauspost/compress` | v1.18.6 | BSD-3-Clause | Copyright (c) 2012 The Go Authors; Copyright (c) 2019 Klaus Post |
| `github.com/ulikunitz/xz` | v0.5.15 | BSD-3-Clause | Copyright (c) 2014-2022 Ulrich Kunitz |
| `go.digitalxero.dev/rpm` | v0.3.4 | MIT | Copyright (c) 2026 Dj Gilcrease |
| `golang.org/x/crypto` | v0.57.0 | BSD-3-Clause | Copyright 2009 The Go Authors |
| `golang.org/x/net` | v0.59.0 | BSD-3-Clause | Copyright 2009 The Go Authors |
| `golang.org/x/text` | v0.43.0 | BSD-3-Clause | Copyright 2009 The Go Authors |

以上组件的完整许可证文本可在各自模块目录或 `go.sum` 所列版本的上游仓库中查阅；`go.mod` / `go.sum` 锁定了构建所用版本。构建产物（Windows 安装包 / 可执行文件）中包含上述组件时，请同时遵守各自的许可证条款。

### 2.3 标准许可证参考文本

#### MIT License（MyGo、`go.digitalxero.dev/rpm` 等）

```text
Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

#### ISC License（coder/websocket）

```text
Permission to use, copy, modify, and distribute this software for any
purpose with or without fee is hereby granted, provided that the above
copyright notice and this permission notice appear in all copies.

THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR
ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN
ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF
OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
```

#### BSD 3-Clause License（Go 扩展库等）

```text
Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

   * Redistributions of source code must retain the above copyright notice,
     this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above copyright notice,
     this list of conditions and the following disclaimer in the documentation
     and/or other materials provided with the distribution.
   * Neither the name of the copyright holder nor the names of its contributors
     may be used to endorse or promote products derived from this software
     without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE
FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR
SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY,
OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

---

## 3. 其他致谢

- **[VTube Studio](https://denchisoft.com/)** — 提供开放稳定的本地插件接口与参数驱动能力。
- **[Live2D Cubism](https://www.live2d.com/)** — 自然眨眼、呼吸与平滑过渡曲线的设计参考来源。
