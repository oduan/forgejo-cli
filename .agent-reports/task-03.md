# Task 3 报告：Registry Model, Aliases, and Lookup

状态：DONE

## RED

命令：

```bash
go test ./internal/registry -v
```

结果摘要：失败，符合预期；缺少 `New` 和 `Operation` 符号。

```text
internal\registry\registry_test.go:6:12: undefined: New
internal\registry\registry_test.go:6:18: undefined: Operation
...
FAIL	github.com/oduan/forgejo-cli/internal/registry [build failed]
```

## GREEN

命令：

```bash
gofmt -w internal/registry/registry.go internal/registry/registry_test.go && go test ./internal/registry -v
```

结果摘要：通过。

```text
=== RUN   TestRegistryLookupUsesAliases
--- PASS: TestRegistryLookupUsesAliases (0.00s)
=== RUN   TestRegistryRejectsDuplicateResourceAction
--- PASS: TestRegistryRejectsDuplicateResourceAction (0.00s)
=== RUN   TestActionsForResourceAreSorted
--- PASS: TestActionsForResourceAreSorted (0.00s)
PASS
ok  	github.com/oduan/forgejo-cli/internal/registry	0.028s
```

## 最终测试

命令：

```bash
go test ./...
```

结果摘要：通过。

```text
?   	github.com/oduan/forgejo-cli/cmd/forgejo	[no test files]
ok  	github.com/oduan/forgejo-cli/internal/cli	0.022s
ok  	github.com/oduan/forgejo-cli/internal/config	0.021s
ok  	github.com/oduan/forgejo-cli/internal/registry	0.016s
```

## 提交

提交 SHA：3bf9c2841861ae98ff56f4dba22da308a80f7202

## Code Review 修复

状态：DONE

### RED（修复）

命令：

```bash
gofmt -w internal/registry/registry_test.go && go test ./internal/registry -v
```

结果摘要：失败，符合预期；新增测试暴露两项问题：

- `TestRegistryCopiesOperationMetadata`：`Lookup()` 返回的 `PathParams` 受到调用方原始 slice 变更影响。
- `TestRegistryRejectsAliasToAlias`：`New()` 未拒绝 alias-to-alias 映射。

```text
=== RUN   TestRegistryCopiesOperationMetadata
    registry_test.go:59: Lookup() PathParams = []string{"mutated-owner", "repo"}, want []string{"owner", "repo"}
--- FAIL: TestRegistryCopiesOperationMetadata (0.00s)
=== RUN   TestRegistryRejectsAliasToAlias
    registry_test.go:79: New() error = nil, want alias-to-alias error
--- FAIL: TestRegistryRejectsAliasToAlias (0.00s)
FAIL
```

### GREEN（修复）

命令：

```bash
gofmt -w internal/registry/registry.go internal/registry/registry_test.go && go test ./internal/registry -v
```

结果摘要：通过。

```text
=== RUN   TestRegistryLookupUsesAliases
--- PASS: TestRegistryLookupUsesAliases (0.00s)
=== RUN   TestRegistryRejectsDuplicateResourceAction
--- PASS: TestRegistryRejectsDuplicateResourceAction (0.00s)
=== RUN   TestRegistryCopiesOperationMetadata
--- PASS: TestRegistryCopiesOperationMetadata (0.00s)
=== RUN   TestRegistryRejectsAliasToAlias
--- PASS: TestRegistryRejectsAliasToAlias (0.00s)
=== RUN   TestActionsForResourceAreSorted
--- PASS: TestActionsForResourceAreSorted (0.00s)
PASS
ok  	github.com/oduan/forgejo-cli/internal/registry	0.015s
```

### 最终测试（修复）

命令：

```bash
go test ./...
```

结果摘要：通过。

```text
?   	github.com/oduan/forgejo-cli/cmd/forgejo	[no test files]
ok  	github.com/oduan/forgejo-cli/internal/cli	(cached)
ok  	github.com/oduan/forgejo-cli/internal/config	(cached)
ok  	github.com/oduan/forgejo-cli/internal/registry	0.017s
```

### 修复提交

修复提交 SHA：08bf2ddee9e264cd9912597bc8a1075841525fa7
