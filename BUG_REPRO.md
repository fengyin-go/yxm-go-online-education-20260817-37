# Bug 是什么

课程查询链路在 store 和 service 层包装错误后丢失 sentinel 语义，handler 层又用直接相等比较分类错误，导致不存在课程被识别成内部错误。

# 如何触发

```bash
go test ./internal/handler -run TestErrorClassificationSurvivesServiceBoundaries -count=20
```

# 错误信息

```text
missing course status = 500, want 404
```
