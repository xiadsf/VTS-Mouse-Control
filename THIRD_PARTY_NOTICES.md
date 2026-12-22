# Third-Party Notices & Open Source Attribution

本项目 **VTS 无面捕插件（VTS-Mouse-Control）** 基于 [MIT License](LICENSE) 开源发布。
本项目在算法移植、待机动作曲线数据及运行时依赖中使用或参考了以下开源项目与组件，在此完整保留各上游项目的原始署名、版权归属声明及许可证文本。

---

## 1. Project AIRI (`moeru-ai/airi`)

- **项目地址**: https://github.com/moeru-ai/airi
- **上游作者 / 团队**: Neko Ayaka / Moeru AI Project AIRI Team (`airi@moeru.ai`, https://github.com/moeru-ai)
- **许可证**: MIT License
- **在本项目中的引用与衍生范围**:
  - `airi_motions.json`：提取自 AIRI (`@proj-airi/stage-ui-live2d` / `use-live2d-motion-magic`) 内置 MAGIC 关键帧数据集（`idle-calm`、`speaking-excited`）。
  - `airi_motions_var.json` 与 `magic_gen.py`：基于上述 AIRI 原始 MAGIC 数据集离线拟合 VAR(2) + 残差重采样生成的扩展曲线。
  - `main.py` 中的数值移植与行为参考：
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

## 2. pywebview

- **项目地址**: https://github.com/r0x0r/pywebview
- **许可证**: BSD 3-Clause License

```text
BSD 3-Clause License

Copyright (c) 2014-2017, Roman Sirokov
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

* Redistributions of source code must retain the above copyright notice, this
  list of conditions and the following disclaimer.

* Redistributions in binary form must reproduce the above copyright notice,
  this list of conditions and the following disclaimer in the documentation
  and/or other materials provided with the distribution.

* Neither the name of the copyright holder nor the names of its
  contributors may be used to endorse or promote products derived from
  this software without specific prior written permission.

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

## 3. pyvts

- **项目地址**: https://github.com/Genteki/pyvts
- **许可证**: MIT License

```text
MIT License

Copyright (c) 2023 Genteki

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

## 4. websockets

- **项目地址**: https://github.com/python-websockets/websockets
- **许可证**: BSD 3-Clause License

```text
Copyright (c) Aymeric Augustin and contributors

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
AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE
FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR
SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY,
OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

---

## 5. aiofiles

- **项目地址**: https://github.com/Tinche/aiofiles
- **许可证**: Apache License 2.0 (https://www.apache.org/licenses/LICENSE-2.0)

```text
Asyncio support for files
Copyright 2016 Tin Tvrtkovic
```

---

## 6. pythonnet (Python.NET)

- **项目地址**: https://github.com/pythonnet/pythonnet
- **许可证**: MIT License

```text
MIT License

Copyright (c) 2006-2021 the contributors of the Python.NET project

Permission is hereby granted, free of charge, to any person obtaining a
copy of this software and associated documentation files (the "Software"),
to deal in the Software without restriction, including without limitation
the rights to use, copy, modify, merge, publish, distribute, sublicense,
and/or sell copies of the Software, and to permit persons to whom the
Software is furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included
in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS
OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL
THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING
FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER
DEALINGS IN THE SOFTWARE.
```

---

## 7. clr_loader

- **项目地址**: https://github.com/pythonnet/clr-loader
- **许可证**: MIT License

```text
MIT License

Copyright (c) 2019-2026 Benedikt Reinartz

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

## 8. bottle

- **项目地址**: https://github.com/bottlepy/bottle
- **许可证**: MIT License

```text
Copyright (c) 2009-2024, Marcel Hellkamp.

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
```

---

## 9. 其他运行时与打包组件

- **proxy_tools** (https://github.com/jtushman/proxy_tools) — MIT License
- **cffi** (https://github.com/python-cffi/cffi) — MIT-0 / MIT License
- **pycparser** (https://github.com/eliben/pycparser) — BSD 3-Clause License, Copyright (c) 2008-2026, Eli Bendersky
- **typing_extensions** (https://github.com/python/typing_extensions) — Python Software Foundation License Version 2 (PSF-2.0)
- **Microsoft.Web.WebView2** (`.NET` Interop / `WebView2Loader.dll`, bundled via `pywebview`) — Copyright (c) Microsoft Corporation, Microsoft WebView2 SDK Redistributable License
- **PyInstaller Bootloader** (https://pyinstaller.org/) — GNU General Public License v2.0 with PyInstaller Bootloader Special Exception（允许用于分发任何协议的独立可执行产物）
- **Python Standard Library & Runtime** (https://www.python.org/) — Python Software Foundation License Version 2 (PSF-2.0)

---

## 10. Go 版依赖（v0.4.2 原生版新增）

Go 版（`go/go.mod`）直接依赖：

- **MyGo** (`github.com/egoist/mygo` v1.0.0-beta.12) — MIT License, Copyright (c) 2026 MyGo contributors — 原生桌面界面与 Windows 安装包构建
- **coder/websocket** (`github.com/coder/websocket` v1.8.14) — ISC License, Copyright (c) 2025 Coder — VTube Studio WebSocket 通信
- **golang.org/x/image** v0.46.0、**golang.org/x/sys** v0.50.0 — BSD 3-Clause License, Copyright 2009 The Go Authors

间接依赖（由上述模块引入）：

- `github.com/ProtonMail/go-crypto` v1.4.1 — BSD 3-Clause License, Copyright (c) 2009 The Go Authors
- `github.com/cloudflare/circl` v1.6.2 — BSD 3-Clause License, Copyright (c) 2019 Cloudflare
- `github.com/ebitengine/purego` v0.11.1 — Apache License 2.0
- `github.com/go-text/typesetting` v0.3.5 — Unlicense OR BSD-3-Clause
- `github.com/klauspost/compress` v1.18.6 — BSD 3-Clause License, Copyright (c) 2012 The Go Authors, Copyright (c) 2019 Klaus Post
- `github.com/ulikunitz/xz` v0.5.15 — BSD 3-Clause License, Copyright (c) 2014-2022 Ulrich Kunitz
- `go.digitalxero.dev/rpm` v0.3.4 — MIT License, Copyright (c) 2026 Dj Gilcrease
- `golang.org/x/crypto` v0.57.0、`golang.org/x/net` v0.59.0、`golang.org/x/text` v0.43.0 — BSD 3-Clause License, Copyright 2009 The Go Authors

以上组件的完整许可证文本可在各自模块目录或 `go.sum` 所列版本的上游仓库中查阅；`go.mod` / `go.sum` 锁定了构建所用版本。Python 版依赖（第 2–9 节）仅在运行或构建 Python 参考实现时使用，Go 原生发行版不依赖它们。
