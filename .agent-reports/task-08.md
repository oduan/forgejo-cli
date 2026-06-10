# Task 8: Wire Resource Commands Through CLI

状态：DONE

## RED 命令摘要

- 命令：`go test ./internal/cli -run 'Test(ResourceCommand|RepoAlias|UnknownResource)' -v`
- 结果：失败（符合预期）
- 摘要：
  - `TestResourceCommandDispatchesToRunner` 退出码为 1，预期 0
  - `TestRepoAliasDispatchesRepositoryCommand` 退出码为 1，预期 0
  - `TestUnknownResourceCommandPrintsHelpfulError` stderr 为空，未包含 `unknown command`

## GREEN 命令摘要

- 命令：`gofmt -w internal/cli/cli.go internal/cli/cli_test.go internal/registry/generated.go && go test ./internal/cli -run 'Test(ResourceCommand|RepoAlias|UnknownResource)' -v`
- 结果：通过
- 摘要：3 个聚焦 CLI 资源命令测试全部 PASS

## 最终测试命令

- 命令：`go test ./... -v`
- 结果：通过
- 摘要：所有包测试 PASS；`internal/config` 中 Windows 权限语义相关测试按既有逻辑 SKIP

## 提交 SHA

aa4865781b434524dbe2c9ab7a2b864bc4322d0c
