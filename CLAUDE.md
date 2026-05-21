# BBS — Claude 协作规则

这是一个用 AI 辅助开发的项目。**所有交互都遵循一套 5 步工作流**,每步对应一个 skill。
本文件是你和 AI 的"宪法":AI 必须遵守,你也要按它来组织对话。

---

## 项目概况

**做什么**:轻量级 BBS(论坛)系统
**领域实体**:User / Board / Thread / Post / Tag / Notification
**核心场景**:用户进入版块(Board)→ 发布主题帖(Thread,可打 Tag)→ 其他用户回帖(Post)→ 触发站内通知(Notification)
**技术栈(示例)**:Python(FastAPI)+ PostgreSQL + TypeScript(React)+ MSW

---

## 5 步工作流

```
┌────────────────────────────────────────────────────────────┐
│  阶段 1: domain-design     领域建模 + 一致性规范            │
│     ↓ 产出 docs/domain/*.md                                │
│  阶段 2: api-design        批量 OpenAPI 契约                │
│     ↓ 产出 openapi/openapi.yaml + docs/api-contracts/*.yaml │
│  阶段 3: mock-align        Claude HTML 的 mock 对齐 OpenAPI │
│     ↓ 产出 frontend/src/mocks/*.ts                         │
│  阶段 4: api-implement     按契约批量实现后端                │
│     ↓ 产出 backend/src/* + migrations + tests              │
│  阶段 5: frontend-wire     前端 mock 切真 API                │
│     + e2e-test             端到端测试                       │
│     ↓ 产出 frontend/src/api/* + tests/e2e/*                │
└────────────────────────────────────────────────────────────┘
```

**每一步都通过文件状态衔接**,AI 不靠记忆传递上下文。文件状态字段:

| 文件 | 状态字段 | 流转 |
|---|---|---|
| `docs/domain/*.md` | front matter `status` | draft → confirmed |
| `docs/api-contracts/*.yaml` | yaml `status` | draft → confirmed → implemented |
| `frontend/src/mocks/*.ts` | 文件头注释 `@status` | placeholder → aligned |
| `backend/src/*` | 代码里 `# R<n>` 注释 | (无,看代码就行) |
| `tests/e2e/*.spec.ts` | 文件头注释 `@covers` | (列出覆盖的 operation_id) |

---

## Skill 触发指南

**你说什么 → 触发哪个 skill**

| 你说的话 | 触发 skill | 它会做什么 |
|---|---|---|
| "做一下用户/版块/主题帖的领域设计" "梳理一下业务实体" | domain-design | 产领域模型 markdown |
| "把 API 设计出来" "出一组接口契约" | api-design | 批量产 OpenAPI + 子契约 |
| "对齐一下 mock" "让前端 mock 符合 OpenAPI" | mock-align | 改 mocks/*.ts 字段 |
| "开始实现 API" "把契约落地" | api-implement | 批量实现后端 |
| "前端接真接口" "切换到真 API" | frontend-wire | 改 frontend/api/*,移除 mock |
| "写 E2E 测试" "做端到端测试" | e2e-test | 写 playwright 测试 |

---

## 总规则(所有 skill 共同遵守)

### A. 文件状态优先

- 不允许跨阶段操作:`api-design` 不能读未 confirmed 的 domain 文档
- 不允许逆流:`api-implement` 不修改契约,只能改 status
- 状态字段是单一事实源,**比对话历史更可信**

### B. 不确定就停下问

- 任何字段不明、规则不清,标 `<需要确认>`,**禁止猜测**
- 跨阶段发现上游遗漏 → 停下报告,提示走对应 skill 修订
- "自己看着办"是最大的 sin

### C. 批量优先,逐个例外

- 设计阶段(domain / api / mock)默认批量出,一次性 review
- 实现阶段(backend / frontend)按层批次推进
- 单个接口/页面深入只在用户明确要求时

### D. 不"顺手"

- ❌ 不"顺手"重构无关代码
- ❌ 不"顺手"加依赖(必须问)
- ❌ 不"顺手"修改 `do_not_touch` 文件
- ❌ 不"顺手"省略测试

### E. 强制透明

- 偏离契约要主动说
- 实现中发现问题要主动报告
- 跳过任何东西要说明原因
- 总结必须包含数字(改了几个文件、几个测试、verify 几个 check 通过)

---

## 全局约定

### 命名

- **代码**:Python `snake_case`,TS `camelCase`,SQL `snake_case`
- **API 路径**:复数资源名,`/api/v1/<resource>`
- **operation_id**:`<verb><Resource>`,如 `createThread`,全局唯一
- **错误码**:`UPPER_SNAKE_CASE`,如 `THREAD_NOT_FOUND`
- **事件名**:`<resource>.<verb>`,如 `thread.updated`
- **指标名**:`<module>_<action>_<measurement>`,如 `threads_create_total`

### 错误响应统一信封

所有错误响应必须遵循:

```json
{
  "error": {
    "code": "THREAD_NOT_FOUND",
    "message": "Human-readable message",
    "details": {},
    "trace_id": "abc123"
  }
}
```

### 审计字段(所有写操作必须落)

- `actor_id`:操作发起人
- `target_id`:操作对象
- `action`:动作名(如 `thread.create`)
- `changed_fields`:变更的字段列表
- `ip`, `user_agent`
- `trace_id`

### 通用字段(所有资源表必备)

- `id`(uuid)
- `created_at`, `updated_at`(timestamp with tz)
- `created_by`(uuid,审计用)
- `deleted_at`(软删除,timestamp,nullable)

### 鉴权方式

- Bearer Token(短期 access_token 15min + refresh_token 30d)
- 所有非公开接口必须 401 if 无 token
- ownership 规则在每个 API 的 schema 里明写

### 可观测必备字段

每个 API 的 logger 调用必带:`trace_id, actor_id, request_id`

### 不可修改的文件(全局 do_not_touch)

- `CLAUDE.md`(本文件)
- `.claude/skills/**`(skill 定义)
- `openapi/openapi.yaml`(由 api-design 维护)
- `backend/migrations/*.sql`(只能新增,不能改已有)
- `docs/domain/*.md` 中 `status: confirmed` 的文件

---

## Verify 命令

| 范围 | 命令 |
|---|---|
| 后端 | `make backend-verify`(= ruff + mypy + pytest + schemathesis) |
| 前端 | `make frontend-verify`(= eslint + tsc + vitest) |
| E2E | `make e2e`(= playwright) |
| 全部 | `make verify` |

**任何 skill 在声称"完成"前必须跑对应 verify 全绿。**

---

## 开始之前

如果这是项目第一次启动:
1. 先读 `docs/00-getting-started.md`(项目导引)
2. 第一步永远是 `domain-design` skill

如果继续已有项目:
1. 看 `docs/domain/` 和 `docs/api-contracts/` 现状
2. 找 status 字段判断到哪一步
3. 用对应 skill 继续
