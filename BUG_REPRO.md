# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

CreateAudit 与同一个 Store 上的 SaveInput、SavePlan、SaveSettlement 并发时，偶尔会返回一个审计快照：Config 来自旧一轮，ResultSHA256 或 Entries 却对应新一轮，场景 ID 相同所以没有报错。请先调查，暂时不要修改代码。请定位具体 Go 文件和符号，解释读取、替换与哈希如何交错成混合代际结果，并给出可核验证据。先不要改仓库代码。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gogo-34
- 仓库地址：https://github.com/zhanglei10281852-gif/gogo-34.git
- parent SHA：b8f28f544dc3503d2dc8da8898f8aa65baa61ea5

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gogo-34.git bug-repro
cd bug-repro
git checkout --detach b8f28f544dc3503d2dc8da8898f8aa65baa61ea5
go test ./store -run "^TestCreateAuditDoesNotMixArtifactGenerations$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./store -run "^TestCreateAuditDoesNotMixArtifactGenerations$" -count=1 -v
=== RUN   TestCreateAuditDoesNotMixArtifactGenerations
    audit_generation_test.go:84: audit combined result artifacts from different generations
--- FAIL: TestCreateAuditDoesNotMixArtifactGenerations (0.04s)
FAIL
FAIL	gridflex/store	0.040s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./store -run "^TestCreateAuditDoesNotMixArtifactGenerations$" -count=1 -v
=== RUN   TestCreateAuditDoesNotMixArtifactGenerations
    audit_generation_test.go:84: audit combined result artifacts from different generations
--- FAIL: TestCreateAuditDoesNotMixArtifactGenerations (0.09s)
FAIL
FAIL	gridflex/store	0.196s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

定位 internal/store/audit.go 与 internal/store/json.go 的具体符号；完整解释多轮读取、独立替换、同 ID 校验为何无法阻止混合代际；证据能对应公开测试；目标仓库零改动。
