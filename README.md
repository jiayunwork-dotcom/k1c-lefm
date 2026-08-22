# k1c-lefm — mode I 线弹性断裂核算命令行工具

k1c-lefm 是一个线弹性断裂力学（LEFM）I 型核算工具：给定含裂纹的构件与远端拉应力（JSON 文件），按 `KI = Y·σ·√(πa)` 算出应力强度因子 KI，与断裂韧度 KIC 比较给出是否失稳（`KI ≥ KIC`）的安全因子，并反演临界裂纹长度 `a_c = (1/π)·(KIC/(Y·σ))²`。它处理两种经典裂纹构型——中心穿透裂纹（Y=1）与单边裂纹（Y=1.12），`σ` 与 `a` 必须有物理意义（都大于 0），可选的板宽 `2b` 约束裂纹不越过半宽。能力边界：只算 I 型裂纹驱动力，平面应变只按厚度判据给出警告（不做三维 J 积分），不做疲劳寿命、探伤工单或巡检台账。应力、韧度、长度单位约定为 MPa、m、MPa√m，KI 与 KIC 直接可比。

## 用法

```text
go run . ki example/center-crack.json
```

打印该算例（中心裂纹，a=0.01 m、σ=200 MPa、KIC=50 MPa√m）的 KI、KI/KIC、稳定性判定与 a_c。`ki` 换成任意子命令即可：

```text
go run . ki example/center-crack.json      # 中心裂纹，KI = σ√(πa) = 35.45 MPa√m
go run . ki example/edge-crack.json        # 边裂纹，Y=1.12 修正
go run . ki example/overloaded.json        # KI 超 KIC，报 UNSTABLE
go run . checks example/center-crack.json  # 交叉规则自检（a×4⇒KI×2、σ×2⇒a_c/4 等）
go run . scan example/edge-crack.json      # 沿裂纹长度扫描 KI，标出失稳区间
go run . compare example/center-crack.json example/edge-crack.json
go run . design example/center-crack.json 2  # 目标安全因子 2 的许用应力与所需 KIC
go run . pinned example/center-crack.json  # 单行数值，方便脚本
go run . help
```

算例 JSON（`example/center-crack.json`）：

```json
{
  "name": "center crack in a wide plate under remote tension",
  "crack": {"type": "center", "a": 0.01, "width": 0.2},
  "loading": {"sigma": 200.0},
  "kic": 50.0,
  "plane_strain": {"thickness": 0.012, "sigma_ys": 400.0}
}
```

`crack.type` 必填：`"center"` 或 `"edge"`。`crack.y` 可选，显式给出时覆盖类型默认值（center=1.0，edge=1.12）。`crack.width` 为板宽 `2b`，可选；给出后要求 `a < b`。`plane_strain` 可选，厚度与屈服强度都给出时才判定 ASTM 平面应变厚度准则 `t ≥ 2.5(KIC/σys)²`，不满足只出警告。未知字段会被拒绝。

## 关键约定

- **公式**：`KI = Y·σ·√(πa)`；中心裂纹退化为 `KI = σ·√(πa)`，与 `√(πa)` 精确一致。
- **比例规则**：a 变为 4 倍则 KI 变为 2 倍、a_c 不变；σ 变为 2 倍则 KI 变为 2 倍、a_c 变为 1/4；Y 从 1 改到 1.12，KI 按比例涨。这些规则被 `checks` 子命令持续自检。
- **失稳**：`KI ≥ KIC` 判失稳；σ=0 时 KI=0，不报失稳。临界长度处 KI 恰等于 KIC。
- **校验**：`σ≤0`、`a≤0`、`Y≤0`、`KIC≤0`，以及给出板宽时 `a≥b`，都以明文写 stderr 并以非零码退出，不会静默返回错误数值。
- **单位**：`σ` 与 `KIC` 用 MPa / MPa√m，长度用 m；不混入 S–N 寿命等其它"损伤"。

## 构建与测试

```text
go build ./...
go test ./...
```

纯标准库，无第三方依赖，无 cgo。

## 许可

MIT，见 [LICENSE](./LICENSE)。
