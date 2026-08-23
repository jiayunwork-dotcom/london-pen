# london-pen：超导体 London 穿透核算命令行工具

读取 JSON profile（超导电子密度 ns、表面磁场 B0 等 SI 量），计算 London 穿透深度
λ_L 以及沿深度的磁场 B(z) 与屏蔽电流 j(z) 剖面，支持半无限与薄膜两种模型。

## 构建 / 运行 / 测试

```text
go build ./...
go run . profile example/nb-film.json
go test ./...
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
