# Bug 是什么

收藏存储在写入 favorites map 时只持有读锁，多个 goroutine 同时创建收藏会并发读写同一个 map。

# 如何触发

```bash
go test -race ./internal/store -run TestFavoriteStoreConcurrentCreatesAreSerialized -count=1
```

# 错误信息

```text
WARNING: DATA RACE
fatal error: concurrent map iteration and map write
```
