# Task 2 报告：Implement Config Package With File Path Override

状态：DONE

## RED / GREEN 命令摘要

- RED（config）：`go test ./internal/config -v`
  - 结果：失败，原因符合预期：`Path`、`EnvConfigPath`、`FileStore`、`Config`、`MaskToken` 未定义。
- GREEN（config）：`gofmt -w internal/config/config.go internal/config/config_test.go && go test ./internal/config -v`
  - 结果：通过。
- RED（CLI config）：`go test ./internal/cli -run 'TestConfig' -v`
  - 结果：失败，原因符合预期：`Options` 尚无 `Env` 字段 / config commands 未实现。
- GREEN（CLI config）：`gofmt -w internal/cli/cli.go internal/cli/cli_test.go && go test ./internal/cli -run 'TestConfig' -v`
  - 结果：通过。

## 最终测试命令

- `go test ./internal/config ./internal/cli -v`
  - 结果：通过。

## 提交 SHA

- 初始 Task 2 提交：`e8934b3d315c2f480edab07338bd1675fc9b43f3`

## Code quality review 修复摘要（2026-06-10）

- RED（config permission）：`go test ./internal/config ./internal/cli -run 'TestFileStoreSaveTightens|TestConfigUnsetTokenCreates' -v`
  - 结果：Windows 上 `TestFileStoreSaveTightensExistingFilePermissions` 按平台限制跳过；`TestConfigUnsetTokenCreatesEmptyConfigWhenMissing` 失败，确认缺文件 unset-token 问题存在。
- GREEN（review fixes）：`gofmt -w internal/config/config.go internal/config/config_test.go internal/cli/cli.go internal/cli/cli_test.go && go test ./internal/config ./internal/cli -run 'TestFileStoreSaveTightens|TestConfigUnsetTokenCreates' -v`
  - 结果：通过（Windows 上权限测试跳过）。
- 最终验证：`go test ./internal/config ./internal/cli -v`
  - 结果：通过（Windows 上权限测试跳过）。

修复内容：

- `FileStore.Save` 写入后显式 `os.Chmod(path, 0o600)`，收紧已有宽权限配置文件。
- `forgejo config unset-token` 对缺失配置文件按空配置处理，成功保存空 token 配置并输出 `Token removed`。

修复提交 SHA：`a12ddd59df87a93b24b5ad02c23b64252e54885f`
