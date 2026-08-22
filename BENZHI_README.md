# k1c-lefm — mode I 线弹性断裂核算命令行工具

k1c-lefm 是线弹性断裂力学（LEFM）I 型核算命令行工具：给定含裂纹构件与远端拉应力的 JSON 文件，按 KI = Y·σ·√(πa) 算出应力强度因子 KI，与断裂韧度 KIC 比较给出失稳判定与安全因子，并反演临界裂纹长度 a_c。纯标准库，无网络依赖，无 cgo。

## 构建 / 运行 / 测试

```text
go build ./...
go run . ki example/center-crack.json   # CLI：核算算例并打印 KI、KI/KIC、稳定性、a_c
go run . checks example/center-crack.json # 交叉规则自检
go test ./...                            # 单元测试（material / fracture / cli）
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

进容器后运行 `go build ./... && go test ./...`，再用 `go run . ki example/center-crack.json` 验证 CLI 输出 KI、KI/KIC、稳定性判定与 a_c。
