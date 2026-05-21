# 5 步工作流速查

## 全景图

```
              用户输入                              AI 产出                                状态字段
              ─────────                              ──────                                ─────────
┌─────────────────────────────────────────────────────────────────────────────────────────────────────┐
│                                                                                                     │
│   "做用户/版块/主题帖/回帖的领域建模"                                                                │
│                            ↓                                                                        │
│   ┌────────────────────────────────────┐                                                            │
│   │  Skill 1: domain-design            │                                                            │
│   │  - 列实体清单(对齐范围)            │  → docs/domain/_index.md                                    │
│   │  - 逐个填字段/关系/状态机/不变量   │  → docs/domain/user.md           status: draft → confirmed  │
│   │  - 跨实体一致性自检                │  → docs/domain/board.md          status: draft → confirmed  │
│   │  - 输出"总览 + D 决策点 + 待补"    │  → docs/domain/thread.md         status: draft → confirmed  │
│   │                                    │  → docs/domain/post.md           status: draft → confirmed  │
│   │                                    │  → docs/domain/tag.md            status: draft → confirmed  │
│   │                                    │  → docs/domain/notification.md   status: draft → confirmed  │
│   └────────────────────────────────────┘                                                            │
│                            ↓ 你批量回复 review                                                       │
│                                                                                                     │
│   "基于这些实体设计 API"                                                                             │
│                            ↓                                                                        │
│   ┌────────────────────────────────────┐                                                            │
│   │  Skill 2: api-design               │                                                            │
│   │  - 检查 docs/domain 全 confirmed   │                                                            │
│   │  - 列 API 清单(对齐范围)           │  → openapi/openapi.yaml         (无 status,机器读)         │
│   │  - 写 OpenAPI 主契约               │  → docs/api-contracts/           status: draft → confirmed  │
│   │  - 每个 endpoint 写业务契约 yaml   │      registerUser.yaml                                      │
│   │  - 跨 API 一致性自检               │      createBoard.yaml                                       │
│   │  - 输出"总览 + 决策点 + 待补"      │      createThread.yaml                                      │
│   └────────────────────────────────────┘      replyPost.yaml ...                                    │
│                            ↓                                                                        │
│                                                                                                     │
│   "对齐前端 mock"  (前提:你有 Claude 出的 HTML)                                                       │
│                            ↓                                                                        │
│   ┌────────────────────────────────────┐                                                            │
│   │  Skill 3: mock-align               │                                                            │
│   │  - openapi-typescript 生成类型      │  → frontend/src/api/types.ts    (机器生成,只读)            │
│   │  - 每个 confirmed API 写 MSW handler│  → frontend/src/mocks/handlers/  @status: placeholder      │
│   │  - 改造现有页面 fetch 接入          │      threads.ts                            → aligned       │
│   │  - 跑 tsc --noEmit 验证             │      boards.ts                                             │
│   │  - 报告 UI/API 不匹配的发现         │      posts.ts / users.ts                                   │
│   └────────────────────────────────────┘                                                            │
│                            ↓ (可选:并行启动 4)                                                       │
│                                                                                                     │
│   "开始实现 API"                                                                                     │
│                            ↓                                                                        │
│   ┌────────────────────────────────────┐                                                            │
│   │  Skill 4: api-implement            │                                                            │
│   │  - 扫 docs/api-contracts/ confirmed │                                                            │
│   │  - 按"层"批次推进:                  │                                                            │
│   │    1) migrations  → 你审 SQL        │  → backend/migrations/0001_*.sql                          │
│   │    2) core (errors / auth / event)  │  → backend/src/core/                                      │
│   │    3) repositories                  │  → backend/src/repositories/                              │
│   │    4) services (R 规则在这层)       │  → backend/src/services/  含 # R1, # R2, ... 注释         │
│   │    5) handlers                      │  → backend/src/handlers/                                  │
│   │    6) tests (单元 + contract)       │  → backend/tests/unit/, tests/contract/                   │
│   │  - 跑 make backend-verify 全绿      │                                                            │
│   │  - 输出实现总结 + 改 status         │      docs/api-contracts/*.yaml  status: confirmed → implemented │
│   └────────────────────────────────────┘                                                            │
│                            ↓                                                                        │
│                                                                                                     │
│   "前端切真接口"                                                                                     │
│                            ↓                                                                        │
│   ┌────────────────────────────────────┐                                                            │
│   │  Skill 5a: frontend-wire           │                                                            │
│   │  - 配置 VITE_API_BASE_URL           │  → frontend/.env.development                              │
│   │  - 切换 MSW 为可选(dev:mock 保留)   │  → frontend/src/main.tsx                                  │
│   │  - 改造 fetch → react-query/orval   │  → frontend/src/api/client.ts                             │
│   │  - 逐页面 smoke test                │                                                            │
│   │  - 修复字段 null 处理 / 错误展示    │                                                            │
│   └────────────────────────────────────┘                                                            │
│                            ↓                                                                        │
│                                                                                                     │
│   "写 E2E 测试"                                                                                      │
│                            ↓                                                                        │
│   ┌────────────────────────────────────┐                                                            │
│   │  Skill 5b: e2e-test                │                                                            │
│   │  - 推导用户旅程清单                 │  → frontend/tests/e2e/journeys/                            │
│   │  - 每个旅程一个 spec                │      01-new-user.spec.ts                                  │
│   │  - 真后端 + Playwright              │      02-post-thread.spec.ts                               │
│   │  - 输出覆盖矩阵(单元/契约/E2E)     │      03-reply-and-notify.spec.ts ...                       │
│   └────────────────────────────────────┘                                                            │
│                                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────────────────────┘
```

## 一行触发词

| 阶段 | 你说什么 | 谁干活 |
|---|---|---|
| 1 | "做 X 的领域建模" | domain-design |
| 2 | "基于这些实体设计 API" | api-design |
| 3 | "对齐前端 mock" | mock-align |
| 4 | "开始实现 API" | api-implement |
| 5a | "前端切真接口" | frontend-wire |
| 5b | "写 E2E" | e2e-test |

## Skill 之间的接力棒(文件状态)

| 阶段 → 下阶段 | 文件 | 接力字段 |
|---|---|---|
| 1 → 2 | `docs/domain/*.md` front matter | `status: confirmed` |
| 2 → 3 / 4 | `docs/api-contracts/*.yaml` | `status: confirmed` |
| 4 → 5a | `docs/api-contracts/*.yaml` | `status: implemented` |
| 3 → 5a | `frontend/src/mocks/**/*.ts` 文件头注释 | `@status: aligned` |

**没有"AI 记得我们说过"。所有上下文写在文件里。**

## 中途出问题的处理

| 问题 | 处理 |
|---|---|
| api-design 时发现领域漏字段 | 停下,提示走 domain-design 修订 → 改 status=draft → 改完 confirmed → 继续 |
| api-implement 时发现契约矛盾 | 停下,提示走 api-design 修订 → 状态回退 |
| mock-align 时发现 UI 字段 API 不给 | 优先改 UI;若必须改 API → 回 api-design |
| frontend-wire 时发现真 API 偏离 OpenAPI | 严重!停下,后端要 api-implement 修补,或 api-design 改契约 |

**不允许 AI"自己看着办"。任何上游问题往上游推。**

## 节奏建议

| 阶段 | 单次 review 时长 | AI 干活时长 | 你的角色 |
|---|---|---|---|
| 1 | 15-30 min | 短 | 拍板范围 + 跨实体决策 |
| 2 | 20-40 min | 短 | 拍板范围 + D 决策 + 待补充 |
| 3 | 10-20 min | 中 | 看字段不匹配 |
| 4 | 10 min × 多次 | 长 | 看 migration / 看实现总结 / 抓偏离 |
| 5a | 30-60 min | 中 | 逐页面手测 |
| 5b | 15-30 min | 中 | 拍板旅程范围 |
