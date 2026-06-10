# Task 8: Wire Resource Commands Through CLI

状态：DONE

## 初始实现 RED 命令摘要

- 命令：`go test ./internal/cli -run 'Test(ResourceCommand|RepoAlias|UnknownResource)' -v`
- 结果：失败（符合预期）
- 摘要：
  - `TestResourceCommandDispatchesToRunner` 退出码为 1，预期 0
  - `TestRepoAliasDispatchesRepositoryCommand` 退出码为 1，预期 0
  - `TestUnknownResourceCommandPrintsHelpfulError` stderr 为空，未包含 `unknown command`

## 初始实现 GREEN 命令摘要

- 命令：`gofmt -w internal/cli/cli.go internal/cli/cli_test.go internal/registry/generated.go && go test ./internal/cli -run 'Test(ResourceCommand|RepoAlias|UnknownResource)' -v`
- 结果：通过
- 摘要：3 个聚焦 CLI 资源命令测试全部 PASS

## 审查修复 RED 命令摘要

- 命令：`go test ./internal/cli -run 'TestRunShowsGeneratedCommandsWithNoArgs|Test(ConfigHelp|ResourceHelp|ConfigGetURLReturnsEmpty|ConfigGetTokenReturnsEmpty)' -v`
- 结果：失败（符合预期）
- 摘要：
  - no-args help 仍包含未由 generated registry 提供的 `notification`
  - `forgejo config` 未列出 config 子命令
  - `forgejo repo` 未列出可用 action
  - 缺失配置文件时 `config get-url` / `config get-token` 返回加载错误

## 审查修复 GREEN 命令摘要

- 命令：`gofmt -w internal/cli/cli.go internal/cli/cli_test.go && go test ./internal/cli -run 'TestRunShowsGeneratedCommandsWithNoArgs|Test(ConfigHelp|ResourceHelp|ConfigGetURLReturnsEmpty|ConfigGetTokenReturnsEmpty)' -v`
- 结果：通过
- 摘要：5 个审查修复聚焦测试全部 PASS

## 最终测试命令

- 命令：`go test ./internal/cli -v && go test ./...`
- 结果：通过
- 摘要：CLI 全量测试 PASS；仓库全量测试 PASS

## 提交 SHA

- 初始实现提交：`aa4865781b434524dbe2c9ab7a2b864bc4322d0c`
- 审查修复提交：提交创建后见最终回复（Git 提交对象无法在同一提交内容中稳定包含自身最终 SHA）
