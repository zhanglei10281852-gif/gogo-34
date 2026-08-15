# BENZHI_README

## 项目说明

- 项目：zhanglei10281852-gif/gogo-34
- 项目用途：GridFlex is an offline, deterministic fleet charging/discharging planner written with the Go standard library. It validates a JSON scenario, builds a time-grid baseline and constrained plan, settles energy/cost/revenue/carbon, persists immutable JSON artifacts, and emits text or JSON reports.
- Go 工具链：`golang:1.22`
- 前端工具链：无

## 标准构建、运行和测试命令

进入容器后执行：

```bash
# 编译
cd '/app' && GOTOOLCHAIN=local go build ./...

# 启动
cd '/app' && GOTOOLCHAIN=local go run ./cmd/gridflex

# 测试
cd '/app' && GOTOOLCHAIN=local go test ./...
```

## Docker 构建和进入容器

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh benzhi-task-34-amd64 linux/amd64
./build_benzhi_docker.sh benzhi-task-34-arm64 linux/arm64
docker run -it benzhi-task-34-amd64:latest
docker run -it --platform linux/arm64 benzhi-task-34-arm64:latest
```

## 题目验证命令

1. 预期退出码 1：`go test ./store -run "^TestCreateAuditDoesNotMixArtifactGenerations$" -count=1 -v`

## Bug 复现

Bug 现象、触发步骤和完整错误信息见 `BUG_REPRO.md`。
