# Bug 复现说明

## Bug 是什么

节点日志查询没有同时约束 node_id 与 user_id，导致跨用户日志混入。

## 如何触发

在含 Bug 的 `env` 中执行受保护的定向测试。测试通过真实生产调用链构造数据并触发题面行为。

## 运行指令

```bash
go test ./protected_tests -v -run TestListNodeLogsEnforcesNodeAndUserScope -count=1
```

## 错误堆栈

以下错误信息来自上述运行指令在含 Bug 环境中的原始失败输出。

```text
--- FAIL: TestListNodeLogsEnforcesNodeAndUserScope
    bug_test.go:61: ListNodeLogs returned
FAIL
```
