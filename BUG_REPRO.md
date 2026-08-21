# Bug 复现说明

## Bug 是什么

统计接口绕过了技能树归属校验，登录用户可以读取其他用户技能树的统计信息。

## 如何触发

在含 Bug 的 `env` 中执行受保护的定向测试。测试通过真实生产调用链构造数据并触发题面行为。

## 运行指令

```bash
go test ./protected_tests -v -run TestStatsRejectsTreeOwnedByAnotherUser -count=1
```

## 错误堆栈

以下错误信息来自上述运行指令在含 Bug 环境中的原始失败输出。

```text
--- FAIL: TestStatsRejectsTreeOwnedByAnotherUser
    bug_test.go:47: Stats allowed an unauthorized tree
FAIL
```
