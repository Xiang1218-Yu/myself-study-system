# Bug 复现说明

## Bug 是什么

删除技能树时使用了错误的清理标识，树节点对应的学习日志未被完整删除。

## 如何触发

在含 Bug 的 `env` 中执行受保护的定向测试。测试通过真实生产调用链构造数据并触发题面行为。

## 运行指令

```bash
go test ./protected_tests -v -run TestDeleteTreeRemovesLogsForEveryDeletedNode -count=1
```

## 错误堆栈

以下错误信息来自上述运行指令在含 Bug 环境中的原始失败输出。

```text
--- FAIL: TestDeleteTreeRemovesLogsForEveryDeletedNode
    bug_test.go:63: DeleteTree left 2 learning logs
FAIL
```
