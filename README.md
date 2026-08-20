# smith-lnet

smith-lnet 是射频集总 L 节匹配核算器：给定源阻抗 Zs = Rs+jXs、负载阻抗 ZL = RL+jXL 与工作频率 f，选出可实现（元件值为正的 L/C）的 L 节拓扑，算出电感、电容、匹配后从源看入的输入阻抗 Zin 与反射系数 |Γ_in|，并给出负载反射系数 Γ_L 在史密斯圆图上的归一化坐标；匹配目标为共轭匹配 Zin = Zs*。纯标准库实现，前端由 Go 同进程提供。

## 固定约定

- 参考阻抗 Z0 默认 50 Ω，输入 JSON 中可用 `z0` 覆盖；归一化与反射系数计算统一走同一 Z0，Γ_L = (ZL−Z0)/(ZL+Z0)。
- Q 定义：L 节设计 Q = sqrt(R_high / R_low − 1)，其中 R_high 是较高一侧电阻（负载/源的并联等效电阻 (R²+X²)/R），R_low 是较低一侧电阻；Q 同时决定串联电抗 X = Q·R_low 与并联电纳 B = Q/R_high。
- 两种 L 节拓扑（钉名称）：
  - `shunt-parallel-then-series`：负载侧先并联一个元件、再向源串联一个元件；
  - `series-then-shunt-parallel`：负载侧先串联一个元件、再向源并联一个元件。
  每种拓扑有两个分支（电抗取正/负），符号决定元件是 L 还是 C；某拓扑的 Q 不可实现时返回「该拓扑无解」，而不是给出负电容。
- 时谐约定：电压电流采用 e^{+jωt}，故电感阻抗 X_L = +ωL、电容阻抗 X_C = −1/(ωC)、电容电纳 B_C = +ωC、电感电纳 B_L = −1/(ωL)。

## 构建 / 运行 / 测试

```text
go build ./...                       # 编译（纯标准库）
go test ./...                        # 单元测试（impedance / network / match）
go run . -match example/50to200.json # CLI：对算例做 L 节匹配
go run . -http :8080                 # Web 控制台：http://localhost:8080
```

## API

- `POST /api/gamma`：`{"zl":{"r":200,"x":0},"z0":50}` → Γ 实部虚部、|Γ|、归一化 z、史密斯圆几何（实部圆/电抗弧/交点）
- `POST /api/match`：`{"zs":{"r":50,"x":0},"zl":{"r":200,"x":0},"f":1e8,"z0":50,"topology":"..."}` → 拓扑名、L、C、Zin、|Γ_in| 与元素明细
- `GET /api/example`：内置 `example/50to200.json`（实 50 Ω 配实 200 Ω，闭式 L/C 可手算）

非法输入（Rs≤0、RL≤0、f≤0、Z0≤0）、纯电抗负载（无法把纯电抗配到电阻）与无解拓扑均返回 JSON error 体，不会 panic。

## Web 界面

`/` 提供静态页面：加载内置算例（或手工修改输入），点「匹配计算」调用 `POST /api/match` 列出 L、C 与 Zin，并在单位圆 SVG 上由 `POST /api/gamma` 的返回值绘制 Γ_L 点、归一化 z 的实部圆与电抗弧及其几何交点。
