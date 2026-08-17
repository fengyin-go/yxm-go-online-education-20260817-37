# Bug 是什么

测验题目和选项切片在创建、存储和读取链路中复用底层数组，调用方修改输入或返回值会污染已保存的测验。

# 如何触发

```bash
go test ./internal/service -run TestQuizQuestionSlicesAreIsolated -count=20
```

# 错误信息

```text
stored option = "被调用方污染", want original
```
