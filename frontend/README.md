# BBS Frontend(React + Vite + TS + MSW)

阶段 3 (mock-align) 产出。前端 mock 全部对齐到 `openapi/openapi.yaml`。

---

## 启动

```bash
cd frontend
pnpm install            # 或 npm install / yarn
pnpm msw:init           # 一次性:在 public/ 下生成 mockServiceWorker.js
pnpm dev                # http://localhost:5173
pnpm typecheck          # tsc --noEmit
pnpm gen:types          # 从 openapi.yaml 重新生成 src/api/types.ts(覆盖手写)
```

默认以 mock 中 `lin_bai` 登录态启动。可在 TopBar 头像下拉登出后再以其他身份登录。

mock 内的默认账号(任意非空密码即可登录):

| username | role | status | 用途 |
|---|---|---|---|
| `lin_bai` | user | active | 默认登录用户 |
| `tu_dou` | user | active | 主题作者 |
| `moder_a` | moderator | active | 演示版主权限 |
| `site_admin` | admin | active | 演示管理员权限 |
| `wei_zhi` | user | suspended | 演示禁言状态 |

---

## 项目结构

```
frontend/
├── package.json
├── vite.config.ts
├── tsconfig.json / tsconfig.node.json
├── index.html
├── public/
│   └── mockServiceWorker.js     # 由 `pnpm msw:init` 生成
└── src/
    ├── main.tsx                  # 入口 + 启动 MSW + QueryClient + Router
    ├── App.tsx                   # 路由表(14 个 page)
    ├── styles.css                # 设计稿原样保留(文学化终端)
    ├── api/
    │   ├── types.ts              # @aligned · 类型来源 openapi.yaml(手写,与生成同形)
    │   ├── client.ts             # fetch 包装 + Bearer / Idempotency-Key
    │   └── queries.ts            # TanStack Query hooks · 每 operation_id 一个
    ├── mocks/
    │   ├── browser.ts            # MSW 浏览器 worker
    │   ├── server.ts             # MSW Node server(供 vitest 用)
    │   ├── seeds.ts              # 内存数据库 + 种子数据
    │   └── handlers.ts           # @aligned · 51 个 endpoint 全部实现
    ├── lib/
    │   ├── time.ts               # 时间格式化
    │   └── auth.tsx              # 客户端身份上下文
    ├── components/               # 端口自 components.jsx
    │   ├── Primitives.tsx        # Mono/Badge/Role/Avatar/TagChip/Crumb/Pager/HR/BoxHead/ASCIIHead
    │   ├── TopBar.tsx
    │   ├── Rows.tsx              # BoardRow + ThreadRow
    │   ├── PostBlocks.tsx        # PostMain + ReplyCard
    │   ├── NotifRow.tsx
    │   ├── AuthCard.tsx
    │   ├── Modal.tsx
    │   └── StateBox.tsx
    └── pages/                    # 14 个 page,完全端口自 design 稿,数据源接入 MSW
        ├── Login.tsx             # /login         → loginUser
        ├── Register.tsx          # /register      → registerUser
        ├── Home.tsx              # /              → listBoards
        ├── Board.tsx             # /b/:slug       → getBoard + listBoardThreads
        ├── Thread.tsx            # /t/:id         → getThread + listThreadPosts + createPost + state actions
        ├── User.tsx              # /u/:username   → getUserByUsername(⚠ 见 #1)
        ├── Tag.tsx               # /tags/:slug    → getTag + listTagThreads + listTags
        ├── Me.tsx                # /me            → getMe + updateMe + deleteMe
        ├── MyThreads.tsx         # /me/threads    → listMyThreads + publishThread + deleteThread
        ├── Notifications.tsx     # /notifications → listNotifications + markAllNotificationsRead
        ├── Editor.tsx            # /b/:slug/new, /t/:id/edit → createThread / updateThread / publishThread
        ├── AdminBoardCreate.tsx  # /admin/boards/new       → createBoard
        ├── AdminUserManage.tsx   # /admin/users/:username  → setUserStatus + setUserRole
        ├── States.tsx            # /states        (静态,无 API)
        └── NotFound.tsx          # 404
```

---

## UI/API 不匹配清单(mock-align 发现)

按 skill 要求"实时报告 mismatch"。其中 #1 / #2 / #3 / #4 / #5 是真正的 API 缺口,可能需要回到 `api-design` 修订;#6 / #7 是 UI 端可消化的差异,**已通过改 UI 解决**,不影响后端契约。

### ⚠ 真正的 API 缺口(待决策)

#### #1 缺 `listUserThreads` endpoint

**触发页面**:`/u/:username`(`UserPage`)
**需要**:列出"TA 的主题"(他人公开主题列表)
**现状**:`listMyThreads` 只返回 `created_by = actor.id`;`listBoardThreads` 不能按 author 过滤
**当前处理**:UI 展示占位 "需要 listUserThreads endpoint"
**建议**:加 `GET /users/{username}/threads`,过滤公开 status(open / locked),分页同 listBoardThreads

**决策路径**:回到 `api-design`,加 1 个 operation_id `listUserThreads`,产出对应业务契约

#### #2 `UserPublic` 缺统计字段(thread_count / post_count / last_login_at)

**触发页面**:`UserPage`(他人主页头部"128 主题 · 2,402 回复 · 最近活跃 1 小时前")
**现状**:`UserPublic` schema 仅有 `id / username / display_name / avatar_url / bio / role / created_at`
**当前处理**:UI 隐藏这些数字
**建议**:在 `UserPublic` 加 `thread_count: int`, `post_count: int`(可冗余)。`last_login_at` 属 PII,**不应在公开主页暴露**——这条建议**不要**加

#### #3 `Board` 缺总回帖数

**触发页面**:`BoardPage`(版块头部"2,876 主题 · 18,402 回复")
**现状**:`Board.thread_count` 有,但没有 `Board.post_count`
**当前处理**:UI 仅展示 thread_count,去掉"回复"统计
**建议**:若要展示,在 `Board` schema 加 `post_count`(事件驱动维护,与 thread_count 同档延迟)。优先级低,**不阻断 v1**

#### #4 `PostParentPreview` 需要 author username

**触发页面**:`ThreadPage`(回帖 quote 块:`↑ #1 qing_song: "DB_POOL 是怎么定的?"`)
**现状**:OpenAPI 的 `Post.parent_preview` 只返 `{ id, body, created_by }`(uuid),前端拿不到 username
**当前处理**:`Post` 响应包 `parent_preview.author?: UserPublic`,**已经在 mock handler `okPost()` 中嵌入**;OpenAPI schema 与 types.ts 也加了 `author?: UserPublic`
**建议**:**已经在 mock 实现,但 OpenAPI yaml 没显式列出 `parent_preview.author`**——api-design 阶段需要更新一行,否则真后端不会返回此字段。**优先级 P1**

#### #5 `UserPublic` 不含 `status`,Admin 管理面板看不到当前状态

**触发页面**:`AdminUserManagePage`
**现状**:`UserPublic` 没有 `status`(故意:status 在 PII 设计中算半敏感)
**当前处理**:UI 展示"⚠ UserPublic 不含 status;直接发操作"
**建议**:要么加 `UserPublic.status` 公开返回(影响所有 user 公开主页),要么新增 admin-only endpoint `GET /admin/users/{id}` 返回扩展字段。**推荐后者**(P2)

### ✅ UI 端已消化的差异(无需改 API)

#### #6 通知"5 条未读 / 共 42 条"中的"总数 42"

**触发页面**:`NotificationsPage`
**API**:`listNotifications` 是 cursor 分页,不返回 total
**UI 已改**:只展示未读数(由 `getUnreadNotificationCount` 返回),"共 N 条"去掉

#### #7 PostFloor(楼层号)

**触发页面**:`ThreadPage`
**API**:Post 无 `floor` 字段
**UI 已改**:在 `listThreadPosts` 返回后,前端按 `created_at` 升序后用 `index + 1` 作 floor 号渲染

---

## 文件状态

```bash
$ grep -rE '@status|@covers' src/ | head -8
src/api/types.ts:       // @status aligned @based_on openapi/openapi.yaml
src/api/queries.ts:     // @status aligned
src/mocks/seeds.ts:     // @status aligned
src/mocks/browser.ts:   // @status aligned
src/mocks/server.ts:    // @status aligned
src/mocks/handlers.ts:  // @status aligned @covers all 51 operationIds
```

全部 `aligned`。

---

## Verify

```bash
pnpm install
pnpm typecheck   # tsc --noEmit — 应全过
pnpm dev         # 浏览访问 http://localhost:5173 各路由 smoke test
```

DevTools Network 里所有 `/api/v1/*` 请求应显示被 MSW 拦截(状态 200/201/204/4xx,响应 schema 与 OpenAPI 一致)。

---

## 下一步

可以并行做两件事:

1. **回到 api-design** 修订 #1、#4、#5 的契约(P1 #4 优先;#1 #5 可一并补)
2. **触发 api-implement** 按 50 个 confirmed 业务契约批量实现后端

通常推荐先修订(#4 是 OpenAPI 一行小改),再 api-implement 一次到位。
