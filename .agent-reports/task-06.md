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

## Second code quality review 修复摘要

### RED

- `go test ./internal/httpclient -v`
  - 结果：失败，符合预期。
  - `TestDoReturnsErrorWhenResponseBodyIsNil` 失败：Doer 返回 non-nil response + nil Body 时发生 panic。
- `go test ./internal/httpclient -run TestDoClosesResponseBodyWhenDoerReturnsResponseAndError -v`
  - 结果：失败，符合预期。
  - `TestDoClosesResponseBodyWhenDoerReturnsResponseAndError` 失败：Doer 同时返回 response 和 error 时 response body 未关闭。

### GREEN

- 修复：Doer 返回 error 时，如果 response/body 存在则先关闭 body，再返回原 error。
- 修复：Doer 返回成功但 response Body 为 nil 时，返回显式错误 `response body is nil`。
- `go test ./internal/httpclient -v`
  - 结果：通过。
- `go test ./internal/httpclient ./internal/output -v`
  - 结果：通过。
- `go test ./...`
  - 结果：通过。

第二轮修复提交：c99bf272e576ea553e6483d17558539930c289f2
