# smith-lnet

smith-lnet 是射频集总 L 节匹配核算器：给定源阻抗 Zs、负载阻抗 ZL 与工作频率 f，选出可实现的 L 节拓扑（负载侧并联再串联 / 负载侧串联再并联）并算出 L、C、Zin 与 |Γ_in|（共轭匹配 Zin = Zs*），同时给出负载反射系数 Γ_L 的史密斯圆图归一化坐标。纯标准库，无网络依赖，无 cgo。

## 构建 / 运行 / 测试

```text
go build ./...             # 编译
go run . -match example/50to200.json   # CLI：L 节匹配算例
go run . -http :8080       # Web 匹配控制台
go test ./...              # 单元测试（impedance / network / match）
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
