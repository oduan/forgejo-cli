# Task 6 报告：Implement HTTP Client and Output Formatting

状态：DONE

## RED / GREEN 命令摘要

### Part A：HTTP client

- RED：`go test ./internal/httpclient -v`
  - 结果：失败，原因符合预期：`Client`、`Request` 等 package symbols 尚不存在。
- GREEN：`go test ./internal/httpclient -v`
  - 结果：通过。

### Part B：output formatting

- RED：`go test ./internal/output -v`
  - 结果：失败，原因符合预期：`WriteBody` 尚不存在。
- GREEN：`go test ./internal/output -v`
  - 结果：通过。

## 最终测试命令

- `go test ./internal/httpclient ./internal/output -v`
  - 结果：通过。
- `go test ./...`
  - 结果：通过。

## 提交 SHA

初始实现提交：caa9a80af151f501fb602d1ac613d86ffc50854f

## Code quality review 修复摘要

### RED

- `go test ./internal/httpclient ./internal/output -v`
  - 结果：失败，符合预期。
  - `TestDoReturnsDefensiveHeaderCopy` 失败：mutate returned `Response.Header` 会修改原始 header map。
  - `TestWriteBodyWithNilWriterReturnsError` 失败：`WriteBody(nil, ...)` panic。

### GREEN

- 修复：`httpclient.Client.Do` 返回 `httpResp.Header.Clone()`。
- 修复：`output.WriteBody` 在 writer 为 nil 时返回 `output writer is nil` 错误。
- `go test ./internal/httpclient ./internal/output -v`
  - 结果：通过。
- `go test ./...`
  - 结果：通过。

修复提交：41b1db37db6f292f919fea406476819efa2c7eb0
