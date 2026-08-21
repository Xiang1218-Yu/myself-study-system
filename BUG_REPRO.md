# Bug 复现说明

## Bug 是什么

目标列表查询放宽了用户过滤条件，导致其他用户仍处于进行中的目标混入当前用户列表。

## 如何触发

在含 Bug 的 `env` 中执行受保护的定向测试。测试通过真实生产调用链构造数据并触发题面行为。

## 运行指令

```bash
go test ./protected_tests -v -run TestGoalListIsScopedToUser -count=1
```

## 错误堆栈

以下错误信息来自上述运行指令在含 Bug 环境中的原始失败输出。

```text
--- FAIL: TestGoalListIsScopedToUser
    bug_test.go:49: ListByUser returned
FAIL
```
