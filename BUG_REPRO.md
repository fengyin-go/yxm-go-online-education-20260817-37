# Bug 是什么

评价资格只排除了 canceled 报名，把 pending 报名也当成有效学习关系，导致未确认报名的用户可以提交评价。

# 如何触发

```bash
go test ./internal/service -run TestReviewRequiresConfirmedEnrollment -count=20
```

# 错误信息

```text
pending enrollment should not be allowed to review
```
