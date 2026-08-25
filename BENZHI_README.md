# dlvo-pot — Go 胶体双球 DLVO 势能 Web/CLI 核算服务（HHF 静电 + 范德华 + 势垒扫描）

dlvo-pot 用解析公式核算胶体双球的静电排斥、范德华吸引与总势能 V(h)，并在间距网格上标出势垒或凝聚倾向。提供 HTTP API（/api/*）与嵌入式 web/ 页面，以及 curve/check CLI，纯标准库。

## 构建 / 运行 / 测试

```text
go build ./...
go run . -http :8080
go run . curve example/latex-1mM.json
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
./build_benzhi_docker.sh dlvo-pot linux/arm64
./build_benzhi_docker.sh dlvo-pot linux/amd64
docker run -it dlvo-pot:latest
```
