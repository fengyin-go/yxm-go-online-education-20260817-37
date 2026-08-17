# Bug 是什么

进度更新链路把 100% 当成未完成状态处理，HTTP 入参、服务状态计算和存储更新之间的状态约定不一致，导致课程章节都完成后报名仍停留在 enrolled。

# 如何触发

```bash
go test ./internal/handler -run TestHTTPProgressAtHundredCompletesEnrollment -count=20
```

# 错误信息

```text
enrollment status = enrolled, want completed
```
