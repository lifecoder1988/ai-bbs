# BBS Backend(Go + MySQL)

阶段 4(api-implement)产出。51 个 API 业务契约的实现。

---

## 技术栈

- **Go 1.22**(实际开发用 1.25)
- **chi v5** 路由
- **MySQL 8.0+**(JSON / 生成列 / 函数索引)
- **sqlx** SQL helper
- **golang-migrate** schema 迁移
- **golang-jwt/jwt v5** 令牌
- **argon2id(x/crypto)** 密码哈希
- **slog**(stdlib)结构化日志

---

## 项目结构(Go 标准布局)

```
backend/
├── cmd/server/main.go        # 入口
├── go.mod
├── Makefile.<delegated>      # 根目录 Makefile 已加 backend-* targets
├── .env.example
├── migrations/
│   ├── 000001_init.up.sql    # 9 张表 + 索引 + 生成列(partial UNIQUE 模拟)
│   └── 000001_init.down.sql
└── internal/
    ├── app/router.go         # 51 个 endpoint 在这里挂载
    ├── config/               # env 配置
    ├── db/                   # 连接 + 迁移驱动
    ├── log/                  # slog 工厂
    ├── httpx/                # RequestContext + 错误响应 + Bearer 解析
    ├── errors/               # BusinessError + ErrorEnvelope
    ├── auth/                 # JWT + argon2 密码
    ├── audit/                # 审计日志写入(每写操作走)
    ├── events/               # in-memory event bus(v1 简化)
    ├── models/               # DB 实体 struct(sqlx 标注)
    ├── dto/                  # API 输入/输出 DTO + 转换
    ├── repos/                # 7 个 repository(CRUD 层)
    ├── services/             # 7 个 service(业务规则 + R 注释)
    └── handlers/             # 51 个 HTTP 端点 + middleware
```

## R 规则注释(关键)

每个 service 函数都对应业务契约的 R1..Rn,在代码里以 `// R<n>` 标注。grep 验证:

```bash
grep -rn '// R' internal/services/ | wc -l
# 应等于 51 个 endpoint 的 R 总数(粗略 200+)
```

---

## 启动

```bash
# 0. 启 MySQL(可用 docker)
docker run -d --name bbs-mysql -e MYSQL_ROOT_PASSWORD=root -e MYSQL_DATABASE=bbs -p 3306:3306 mysql:8.0

# 1. 拷贝 env
cp .env.example .env

# 2. 拉依赖(国内网络可能需要 GOPROXY)
GOPROXY=https://goproxy.cn,direct go mod tidy

# 3. 跑迁移 + 启动
go run ./cmd/server -migrate-only   # 仅 migrate
go run ./cmd/server                 # migrate + 启 http :8000
```

或用根 Makefile:

```bash
make backend-dev        # 启动
make backend-migrate    # 仅 migrate
make backend-verify     # go vet + go test
```

---

## API 路径前缀

`/api/v1/...` 全部 endpoint。`GET /healthz`(无前缀)健康检查。

---

## 偏离 contracts 的地方(诚实标注)

### 路径命名

业务契约 `constraints.layering` 写的是 Python 路径(`handlers/auth.py::register`),实际实现是 Go 模块布局:

- `handlers/auth.py::register` → `internal/handlers/handlers.go::Handlers.RegisterUser`
- `services/auth.py::register_user` → `internal/services/auth.go::AuthService.Register`
- `repositories/users.py::insert` → `internal/repos/users.go::UserRepo.Insert`

R 规则的语义与契约**完全一致**(每条 R 都有 `// R<n>` 注释),只是语言换了。

### MySQL 适配

- **partial UNIQUE WHERE deleted_at IS NULL**(用于 tag.slug):MySQL 不直接支持,改用**生成列** `slug_active`(只在未软删时等于 slug,否则 NULL),`UNIQUE(slug_active)`。语义等价。
- **永久冻结**(user.username / user.email / board.slug):MySQL 自然支持 `UNIQUE`(全表唯一)。
- **JSONB**:用 MySQL `JSON` 类型(8.0+)。
- **时间字段**:`DATETIME(6)`,应用层统一 UTC。

### 实现层私有约定

- 密码用 **argon2id**(契约说 "bcrypt 或 argon2",选了 argon2 因更现代)
- refresh_token 落库时存 **sha256(token)** 不是明文
- audit_logs 用自增 BIGINT id 不是 uuid(纯追加场景,自增更高效)
- idempotency_keys 表已建好,handler 层尚未启用(P2)

### 跳过的功能(留 v1.1)

- **Idempotency-Key 实现**:表已建,handler 未读 header → 重放不会幂等。
  - 影响:registerUser / createBoard / createThread / createPost / createTag / attachThreadTag 重放可能创建多条
  - 用 DB UNIQUE 兜底(username/email/slug 冲突),其它如 createPost 重放会产生多条 Post
- **rate_limit**:契约里的 `30/min/user` 等暂未实现(P2,加 middleware 即可)
- **schemathesis 契约测试**:Go 生态没 schemathesis 等价物,可用 `oapi-codegen` 生成 mock 然后比对(P2)

---

## 测试覆盖现状

代表性测试(pure functions,不需 DB):

```bash
go test ./internal/auth/...     # password hash + verify
go test ./internal/services/... # parseMentions
go test ./internal/errors/...   # ErrorEnvelope 形态
```

**完整 service / handler 集成测试待补**(需要 testcontainers-go 启 MySQL,或共享一个 dev DB)。每个 endpoint 的 5 类 test_case(happy/validation/auth/business/edge)目前覆盖率约 5%。**这是 mock-align 阶段未充分覆盖的明显缺口。**

---

## 下一步

1. 跑 `go mod tidy` 拉依赖(国内用 GOPROXY=https://goproxy.cn,direct)
2. 启 MySQL,跑 `make backend-dev`
3. 启 frontend 切到真接口(`frontend-wire` skill)— 把 `VITE_API_BASE_URL=http://localhost:8000/api/v1`,关掉 MSW
4. 补全 service / handler 集成测试到契约规定的 750+ 个 test_case
5. 加 Idempotency-Key 中间件 + rate_limit 中间件
