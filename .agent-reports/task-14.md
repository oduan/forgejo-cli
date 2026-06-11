# Task 14 报告：GitHub Actions CI 和 Release Automation

状态：DONE

## 初始实现

- 初始提交 SHA：`18c6685`

## 初始 RED 命令摘要

- 命令：`go test ./internal/... -run TestWorkflow -v`
- 结果：失败，符合预期。
- 关键失败原因：`internal/docs/workflow_test.go` 读取 `../../.github/workflows/ci.yml` 失败，workflow 文件尚不存在。

## 初始 GREEN 命令摘要

- 命令：`go test ./internal/... -run TestWorkflow -v`
- 结果：通过。
- 覆盖断言：CI workflow 包含 `go test ./...`、`go vet ./...`、`go build ./cmd/forgejo`；Release workflow 使用 `v*` tag 触发、`permissions: contents: write`、linux/darwin/windows 构建目标、release asset 上传、checksums 引用。

## 质量评审修复 RED 命令摘要

- 命令：`go test ./internal/... -run TestWorkflow -v`
- 结果：失败，符合预期。
- 关键失败断言：
  - CI workflow 缺少 `permissions:` 和 `contents: read`。
  - Release workflow 缺少 `mkdir -p "dist/$name"`。
  - Release workflow 缺少 `actions/upload-artifact` 和 `actions/download-artifact`。
  - Release workflow 缺少 `publish:` + `needs: build` 的单次发布 job 结构。

## 质量评审修复 GREEN 命令摘要

- 命令：`go test ./internal/... -run TestWorkflow -v`
- 结果：通过。
- 修复内容：
  - CI workflow 添加最小权限 `permissions: contents: read`。
  - Release workflow 在构建前创建 `dist/$name`。
  - Release workflow 拆分为矩阵 `build` job 和单独 `publish` job。
  - 矩阵 build job 使用 `actions/upload-artifact@v4` 上传平台产物和 checksums。
  - publish job 使用 `actions/download-artifact@v4` 下载所有产物，并仅调用一次 `softprops/action-gh-release@v2` 发布。

## 最终测试命令

- 命令：`go test ./internal/... -run TestWorkflow -v`
- 结果：通过。
- 命令：`go test ./...`
- 结果：通过。

## 提交 SHA

- 初始提交 SHA：`18c6685`
- 修复提交 SHA：本报告随修复提交一起提交；最终完整 SHA 见任务完成回复。
