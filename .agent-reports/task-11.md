# Task 11 报告：Complete CLI Help and End-to-End Command Tests

状态：DONE

## 初始实现 RED

- 命令：`go test ./internal/cli -run 'Test.*(Help|Issue)' -v`
- 结果：失败（符合预期）
- 失败摘要：`TestUnknownResourceCommandPrintsHelpfulError` 失败；未知资源动作只输出 `unknown command: forgejo repo missing-action`，未输出 `Usage: forgejo repo <action>` 和动作列表（如 `get`）。

> 备注：新增的 issue list/create 端到端测试在当前基础行为上已通过；为覆盖 Task 11 的“Missing action prints usage/actions for the resource”要求，补充未知动作帮助断言并观察到 RED。

## 初始实现 GREEN

- 命令：`gofmt -w internal/cli/cli.go internal/cli/cli_test.go && go test ./internal/cli -run 'Test.*(Help|Issue)' -v`
- 结果：通过
- 摘要：聚焦 CLI help/issue 测试全部 PASS。

## Code Review 修复 RED

- 命令：`gofmt -w internal/cli/cli_test.go && go test ./internal/cli -v`
- 结果：失败（符合预期）
- 失败摘要：新增 `TestActionNamesAreSortedAndDeduplicated` 后编译失败：`undefined: actionNames`，证明稳定排序/去重行为尚未实现。

## Code Review 修复 GREEN

- 命令：`gofmt -w internal/cli/cli.go internal/cli/cli_test.go && go test ./internal/cli -v`
- 结果：通过
- 摘要：资源帮助动作名现在经 `actionNames` 去重并按字母序排序；no-args 帮助测试调整为验证稳定结构和代表性命令（`config`、`repo`、`repository`、`user`），不再耦合完整 generated registry 长尾列表。

## 最终验证

- 命令：`go test ./internal/cli -v`
- 结果：通过
- 命令：`go test ./... -v`
- 结果：通过（Windows 权限相关测试按既有逻辑 SKIP）
- 命令：`go build ./cmd/forgejo`
- 结果：通过

## 变更摘要

- 为 `issue list` 缺少 path 参数、带 query 请求、`issue create --body-json` POST/body/auth/path 添加 httptest 端到端测试。
- 未知资源动作现在会在 stderr 中输出 unknown command，并追加该资源的 Usage 与 Actions 列表。
- 资源帮助动作列表现在稳定排序并去重。
- no-args 帮助测试保留代表性命令断言，移除对完整 403-operation-derived 列表的强耦合。
- 保持成功 API 响应输出到 stdout，诊断/错误输出到 stderr。

## 提交

- 初始提交 SHA：`9cc445a`
- 修复提交 SHA：提交创建后在最终回复中报告（Git 提交对象无法可靠自包含自身最终 SHA）。
