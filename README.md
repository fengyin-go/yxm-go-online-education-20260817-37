# 在线教育系统（online-education）

一个纯 Go 标准库（`net/http`，零第三方依赖）实现的在线教育后端服务。采用 `cmd/internal/pkg` 标准工程分层，内置鉴权/限流中间件，可编译、可测试、可运行。

## 功能特性

- 课程体系：分类、讲师、课程、章节四级结构；课程状态机 `draft → published ⇄ offline`。
- 报名与学习：报名状态机 `pending → enrolled → completed / canceled`；学习进度追踪，章节全部完成后自动完成报名。
- 证书：报名完成自动颁发结课证书（证书编号唯一）。
- 评价：仅报名用户可评价，支持平均评分。
- 收藏：用户收藏/取消收藏课程。
- 测验：多题目测验，提交答案自动评分与判定及格。
- 鉴权中间件：Bearer Token 校验（`AUTH_TOKEN` 环境变量，为空则放行）。
- 限流中间件：按客户端 IP 固定窗口限流（`RATE_LIMIT` 每分钟次数）。
- 请求日志、panic 恢复中间件。
- 多维度统计：课程/报名/热门课程/讲师/学习进度。
- 导入导出：课程 JSON 导入与课程/报名 JSON 导出。
- 聚合视图：课程详情、关键词搜索、用户学习看板。

> 金额字段（课程 `price`、报名 `amount`）统一使用 **int64「分」** 表示，避免浮点精度问题。

## 目录结构

```
origin/
├── cmd/server/main.go
├── internal/
│   ├── app/          # 依赖装配
│   ├── config/       # 环境变量配置
│   ├── middleware/   # 鉴权/限流中间件
│   ├── model/        # 领域模型 + 校验 + 状态机
│   ├── store/        # 数据访问接口 + 内存实现
│   ├── service/      # 业务逻辑
│   └── handler/      # HTTP 路由 + 处理器
└── pkg/
    ├── httpx/        # 统一响应/分页/JSON
    ├── idgen/        # ID 与短码生成
    └── logger/       # 分级日志
```

## 运行

```bash
cd origin
go run ./cmd/server
# 或
go build -o edu-server ./cmd/server && ./edu-server
```

环境变量：

| 变量 | 默认 | 说明 |
|------|------|------|
| `PORT` | 8080 | 监听端口 |
| `ADDR` | `:8080` | 监听地址（优先于 PORT） |
| `MAX_PAGE_SIZE` | 100 | 分页最大每页条数 |
| `AUTH_TOKEN` | 空 | 鉴权令牌（为空则鉴权中间件放行） |
| `RATE_LIMIT` | 0 | 每客户端每分钟最大请求数（0 不限流） |
| `LOG_LEVEL` | info | debug / info / warn / error |

## API 一览

统一响应结构：`{"code":0,"message":"ok","data":...}`；错误码 400/401/404/409/429/500。

### 分类 / 讲师 / 课程 / 章节

| 方法 | 路径 | 说明 |
|------|------|------|
| POST/GET/PUT/DELETE | `/api/categories` | 分类 CRUD |
| POST/GET/PUT/DELETE | `/api/instructors` | 讲师 CRUD |
| POST/GET/PUT/DELETE | `/api/courses` | 课程 CRUD |
| POST | `/api/courses/{id}/publish` | 发布课程 |
| POST | `/api/courses/{id}/offline` | 下架课程 |
| GET | `/api/courses/{id}/chapters` | 课程章节列表 |
| GET | `/api/courses/{id}/rating` | 课程评分 |
| GET | `/api/courses/{id}/detail` | 课程聚合详情 |
| POST | `/api/courses/{id}/chapters` | 追加章节 |
| PUT/DELETE | `/api/chapters/{id}` | 更新/删除章节 |

### 报名 / 学习 / 评价

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/enrollments` | 报名 |
| GET | `/api/enrollments` | 报名列表 |
| POST | `/api/enrollments/{id}/confirm` | 确认报名 |
| POST | `/api/enrollments/{id}/complete` | 完成课程 |
| POST | `/api/enrollments/{id}/cancel` | 取消报名 |
| POST | `/api/progress` | 开始学习章节 |
| GET/PUT | `/api/progress/{id}` | 查询/更新进度 |
| GET | `/api/enrollments/{id}/progress` | 报名进度明细 |
| POST/GET/DELETE | `/api/reviews` | 评价提交/列表/删除 |

### 证书 / 收藏 / 测验

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/certificates` | 证书列表 |
| GET | `/api/certificates/{id}` | 证书详情 |
| POST/GET/DELETE | `/api/favorites` | 收藏/列表/取消 |
| POST/GET/DELETE | `/api/quizzes` | 测验 CRUD |
| POST | `/api/quizzes/{id}/submit` | 提交测验答案 |

### 统计 / 导入导出 / 聚合

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/stats/courses` | 课程统计 |
| GET | `/api/stats/enrollments` | 报名统计 |
| GET | `/api/stats/popular` | 热门课程 |
| GET | `/api/stats/instructors` | 讲师统计 |
| GET | `/api/stats/learning` | 学习进度统计 |
| GET | `/api/export/courses` | 导出课程 |
| GET | `/api/export/enrollments` | 导出报名 |
| POST | `/api/import/courses` | 导入课程 |
| GET | `/api/search/courses?q=` | 课程搜索 |
| GET | `/api/users/{id}/dashboard` | 用户学习看板 |

## 业务闭环示例

```bash
# 1. 建分类、讲师
curl -s -X POST localhost:8080/api/categories -d '{"name":"编程"}'
curl -s -X POST localhost:8080/api/instructors -d '{"name":"王老师","email":"w@x.com"}'

# 2. 建课程 + 章节 + 发布
curl -s -X POST localhost:8080/api/courses -d '{"title":"Go 入门","category_id":"<cat>","instructor_id":"<inst>","price":9900}'
curl -s -X POST localhost:8080/api/courses/<course>/chapters -d '{"title":"第一章","order":1}'
curl -s -X POST localhost:8080/api/courses/<course>/publish

# 3. 报名、确认、学习、完成（自动发证书）
curl -s -X POST localhost:8080/api/enrollments -d '{"course_id":"<course>","user_id":"u1"}'
curl -s -X POST localhost:8080/api/enrollments/<enroll>/confirm
curl -s -X POST localhost:8080/api/progress -d '{"enrollment_id":"<enroll>","chapter_id":"<ch>","user_id":"u1"}'
curl -s -X PUT localhost:8080/api/progress/<progress> -d '{"percent":100}'
curl -s localhost:8080/api/certificates?user_id=u1
```

## 测试

```bash
go test ./...
```
