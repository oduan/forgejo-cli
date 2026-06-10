# Task 4 报告：Resource Argument Parsing and Body Loading

状态：DONE

## 初始 TDD 记录

### RED

命令：

```bash
go test ./internal/execute -run TestParseInvocation -v
```

结果摘要：失败，符合预期。失败原因是 `ParseInvocation` 尚未实现，测试编译失败：`undefined: ParseInvocation`。

### GREEN

命令：

```bash
gofmt -w internal/execute/parse.go internal/execute/parse_test.go && go test ./internal/execute -run TestParseInvocation -v
```

结果摘要：通过。7 个 `TestParseInvocation...` 测试全部 PASS。

## Code Review 修复 TDD 记录

### RED

命令：

```bash
gofmt -w internal/execute/parse_test.go && go test ./internal/execute -run TestParseInvocation -v
```

结果摘要：失败，符合预期。

- `TestParseInvocationRequiresStdinForBodyDash` 触发 nil stdin panic，证明 `--body -` 缺少显式错误处理。
- 新增 flag-as-value 用例覆盖 `--query --body-json {}` 与 `--body-json --query`，用于约束缺失值错误。

### GREEN

命令：

```bash
gofmt -w internal/execute/parse.go internal/execute/parse_test.go && go test ./internal/execute -run TestParseInvocation -v
```

结果摘要：通过。10 个 `TestParseInvocation...` 测试全部 PASS。

## 最终测试命令

```bash
go test ./internal/execute -run TestParseInvocation -v
go test ./...
```

结果摘要：两条命令均通过。

## 提交 SHA

初始实现提交：adc8cbd

修复提交：待提交后补充。
