# 容器部署

仓库内 `Dockerfile` 与 `benzhi.Dockerfile` 内容一致，支持两个目标架构。

```bash
./build_docker.sh hwj-gowork-0019:amd64 linux/amd64
./build_docker.sh hwj-gowork-0019:arm64 linux/arm64
docker run --rm --network none hwj-gowork-0019:amd64 go test ./...
```

容器固定使用 `GOTOOLCHAIN=local`，项目没有第三方依赖，可在无网络环境完成测试、静态检查和构建。
