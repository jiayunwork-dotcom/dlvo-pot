# dlvo-pot：胶体双球 DLVO 相互作用核算工具

dlvo-pot 用解析公式核算胶体双球的静电排斥（HHF）、范德华吸引与总势能 V(h)，并在间距网格上标出势垒或凝聚倾向。输入粒径、表面电位、Hamaker 常数、离子强度与间距，输出势能以焦耳（J）计并附 kT 倍数。

## 构建 / 运行 / 测试

```text
go build ./...
go run . -http :8080            # Web 服务，浏览器打开 http://localhost:8080/
go run . curve example/latex-1mM.json   # 命令行曲线与势垒
go test ./...
```

其他子命令与算例格式见项目 `README.md`：`v`、`check`、`version`、`help`；另有高盐算例 `example/silica-100mM.json`（势垒消失、标凝聚倾向）。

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
