# dlvo-pot

dlvo-pot 是一个胶体双球 DLVO 相互作用核算工具。用户给出粒径半径、表面电位、Hamaker 常数、离子强度与表面间距，它用解析公式计算静电排斥（Hogg–Healy–Fuerstenau 常数电位近似）、范德华吸引（等半径球 V_vdW = −A R / (12 h)）与总势能 V(h)，并在间距网格上标出势垒高度与位置；势垒消失时明确标凝聚倾向。它只做双球 DLVO 核算——不做吸附等温线、不做覆盖率、不做涂料配方。

## 用法

Web 服务（浏览器交互，推荐）：

```text
go run . -http :8080
```

打开 <http://localhost:8080/>：从「预置算例」加载 `latex-1mM`，点「扫描曲线与势垒」即可看到势垒高度与 V(h) 折线；所有数字都来自后端 `/api/*`，页面不本地重算。把参数改成高盐/大 Hamaker（例如示例 `silica-100mM`）可以看到势垒消失并标凝聚倾向。

命令行：

```text
# 单间距核算
go run . v example/latex-1mM.json 5

# 间距扫描并打印逐点 V(h) 与势垒
go run . curve example/latex-1mM.json
go run . curve example/latex-1mM.json --points 400 --log   # 对数网格，近距更密

# 交叉规则自查（I 升 / A 加大 / R 加倍）
go run . check example/latex-1mM.json
```

`example/latex-1mM.json` 是乳胶粒子在 1 mM 低盐下的算例（R=50 nm、ψ=50 mV、A=1e-20 J），应出现约 74 kT 的正势垒；`example/silica-100mM.json` 是高盐算例，势垒消失、标凝聚倾向。

## HTTP API

| 路径 | 方法 | 作用 |
|------|------|------|
| `/api/v` | POST | 单间距核算：输入参数 + `h_nm` → V_el、V_vdW、V（J 与 kT） |
| `/api/curve` | POST | 间距扫描：输入参数 + `h_min_nm`/`h_max_nm`/`points` → V(h) 曲线 + 势垒 |
| `/api/check` | POST | 对给定参数执行交叉规则自查 |
| `/api/examples` | GET | 列出 example/ 下的算例 |
| `/api/example?name=…` | GET | 返回某个算例的 JSON |
| `/api/model` | GET | 模型、单位与校验规则说明 |
| `/api/health`、`/api/version` | GET | 存活与版本 |

请求体示例（`POST /api/v`）：

```json
{
  "radius_nm": 50,
  "psi_v": 0.05,
  "hamaker_j": 1e-20,
  "ionic_molar": 0.001,
  "h_nm": 5
}
```

响应中的三个势能字段统一为焦耳（J），另有 `v_kT` 给出相对热动能的倍数，单位始终有声明。

## 关键约定

- 静电排斥钉 **Hogg–Healy–Fuerstenau（HHF）常数电位近似**，等半径等电位双球。
- Debye 参数钉 1-1 电解质：κ = √(2 e² N_A I / (ε ε0 k_B T))。离子强度升一个数量级，Debye 长度缩为约 1/√10 倍。
- 范德华钉闭合形式 V_vdW = −A R / (12 h)：随 h 反比、随 R 与 A 正比。近距 h 小于 0.3 nm 的截断时势能发散，直接拒绝。
- 势垒在 h 网格的局部极大值中取最高正峰；全程 V<0 或无正峰时明确标「凝聚倾向」，不硬造势垒。
- 非法输入（h≤0、R≤0、I≤0、A≤0、T≤0、缺字段、非法 JSON）一律返回 4xx 与 `{"ok":false,"error":"…"}`；CLI 则写 stderr 并以非零退出码结束。

## 构建与测试

```text
go build ./...
go test ./...
go test -count=1 -run TestBarrierLowerAtHigherI ./internal/cross
```

## 目录

- `internal/phys/` — 物理内核：常量、单位、参数校验、Debye 参数、HHF 静电项、范德华项、总势能、最小间距截断
- `internal/barrier/` — 间距网格（等距/对数）、V(h) 扫描、局部极大值、主势垒与凝聚判定、曲线报告
- `internal/cross/` — 交叉规则：I 升 Debye 变短/势垒下降、A 加大势垒下降、R 加倍 |V_vdW| 加倍、V_vdW ∝ 1/h
- `internal/webapi/` — 薄 HTTP 层：请求解析、路由、JSON 错误体
- `example/` — 离线小算例
- `web/` — 静态前端（由 Go 同进程提供）
