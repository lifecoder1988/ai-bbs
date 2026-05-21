---
name: mock-align
description: 阶段 3。把 Claude 出的静态 HTML/前端代码里的 mock 数据,改造成符合 OpenAPI 的形态。基于 openapi/openapi.yaml 生成类型,用 MSW 包装 mock,在前端跑时拦截请求返回 mock 数据。不动 UI 视觉。当用户说"对齐 mock"、"mock 接 OpenAPI"、"让前端 mock 符合契约"时触发。前置:openapi/openapi.yaml 必须存在且对应的业务契约 status=confirmed。
---

# 阶段 3:Mock 对齐 OpenAPI

## 这个 skill 解决的核心问题

Claude design 给你的 HTML/前端代码里,mock 数据是它**猜的字段**:

```js
const mockUser = { id: 1, name: '张三', avatar: '...' }
```

但 OpenAPI 契约定义可能是:

```yaml
User:
  id: string (uuid)
  email: string
  name: string
  avatar_url: string (uri, nullable)
```

字段名、类型、可空性全不一样。如果不在这一步发现,后端实现完再切真接口时,前端要大改。

**这一步的价值**:用 1-2 小时把所有 mock 改成 OpenAPI 形态,提前暴露 UI/API 不匹配,**改图比改代码便宜 10 倍**。

---

## 前置检查

```bash
test -f openapi/openapi.yaml
ls docs/api-contracts/*.yaml
```

读每个业务契约的 status。如果**全部** draft → 拒绝:

```
❌ 无法对齐 mock。

原因:openapi/openapi.yaml 对应的业务契约还没有任何 confirmed 项。
mock 对齐应在 API 契约稳定后进行,否则会反复改。

请先 review api-design 产出 → confirm → 再回来。
```

如果**部分** confirmed → 只对齐 confirmed 的部分,告诉用户跳过了什么。

---

## 工作流程

### 1. 列出现状

```bash
ls frontend/src/pages/
ls frontend/src/mocks/  # 如果有
ls frontend/src/api/    # 如果有
grep -r "mock" frontend/src/ | head -20  # 找现有 mock 在哪
```

报告:

```
现状:
- 前端有 N 个页面,M 个组件
- 现有 mock 散落在: pages/UserList.tsx (硬编码 mockUsers), pages/Board.tsx, ...
- 还没有统一的 mocks/ 目录
- 还没有从 OpenAPI 生成的 types
```

### 2. 读模板

- view `mock-template.ts`(MSW handler 模板)
- view `examples/users-mock.ts`(范例)
- view `cli-commands.md`(生成命令)

### 3. 生成 OpenAPI 类型 + Client(机器做)

```bash
# 生成 TypeScript 类型
npx openapi-typescript openapi/openapi.yaml -o frontend/src/api/types.ts

# (可选)生成 client
npx orval --input openapi/openapi.yaml \
          --output frontend/src/api/client.ts \
          --client react-query
```

这一步是**机器输出**,不要手改 `frontend/src/api/types.ts` 或 `client.ts`。

### 4. 建 MSW mock handlers

对每个 confirmed 的 API,在 `frontend/src/mocks/handlers/<resource>.ts` 写 handler:

```ts
// @status aligned
// @covers createTask, getTask, updateTask, listTasks, deleteTask

import { http, HttpResponse } from 'msw'
import type { Task } from '../../api/types'

const tasks: Task[] = [
  { id: '...', project_id: '...', title: '...', status: 'todo', ... }
]

export const taskHandlers = [
  http.post('/api/v1/projects/:projectId/tasks', async ({ params, request }) => {
    // 实现 createTask 的 mock 逻辑
  }),
  // ...
]
```

**关键**:mock 数据必须是 `Task` 类型(从 OpenAPI 生成),IDE 立刻报错任何字段不匹配。

### 5. 改造现有页面

对每个使用旧 mock 的页面:

```tsx
// 改前
const mockUsers = [{ id: 1, name: '张三' }]

// 改后(MSW 自动拦截 fetch / axios)
const { data: users } = useQuery({
  queryKey: ['users'],
  queryFn: () => fetch('/api/v1/users').then(r => r.json())
})
```

或如果用了 orval 生成 client:

```tsx
const { data: users } = useListUsers()  // 类型自动来自 OpenAPI
```

**这一步只改"数据来源",不动视觉**。如果发现字段渲染不上(比如 UI 用了 `avatar` 但 API 是 `avatar_url`)→ 改 UI 字段引用,**不改 API**。

### 6. 发现 UI/API 不匹配

实际操作中你会发现:

```
⚠️ 发现 UI 与 OpenAPI 不一致:

| 页面 | UI 期望字段 | API 字段 | 处理 |
|---|---|---|---|
| UserCard.tsx | avatar | avatar_url | ✅ 已改 UI 引用 |
| TaskRow.tsx | priority(string) | priority(enum) | ✅ 已加映射 |
| Board.tsx | 任务的 author 名字 | API 只返回 created_by(id),无 name | ⚠️ 需 API 决定:join 还是单独查? |

最后一项需要决策:
A. API 改成返回 expanded author 对象
B. 前端再调一次 GET /users/{id}
C. API 加 ?expand=author 参数

请决定。如选 A 或 C,需要回到 api-design 修订契约。
```

**关键原则**:发现不匹配时优先**改 UI**(成本低),除非真的需要 API 提供更多数据。需要改 API → 停下来 → 回 api-design。

### 7. MSW 启动接入

修改 `frontend/src/main.tsx`(或对应入口):

```ts
if (import.meta.env.DEV) {
  const { worker } = await import('./mocks/browser')
  await worker.start()
}
```

跑前端 dev server 确认:
- ✅ 页面正常加载
- ✅ Network 显示请求被 MSW 拦截
- ✅ 类型检查通过 `tsc --noEmit`

### 8. 更新 mock 文件状态

每个 mock 文件顶部:

```ts
// @status aligned
// @covers <operation_id 列表>
// @aligned_at 2026-05-21
// @based_on openapi/openapi.yaml (commit: <hash>)
```

### 9. 输出总结

```markdown
## Mock 对齐总结

### 生成的文件
- frontend/src/api/types.ts        (auto-gen, 从 OpenAPI)
- frontend/src/api/client.ts       (auto-gen)
- frontend/src/mocks/handlers/users.ts
- frontend/src/mocks/handlers/projects.ts
- frontend/src/mocks/handlers/tasks.ts
- frontend/src/mocks/browser.ts
- frontend/src/mocks/server.ts(给测试用)

### 改造的页面
| 页面 | 旧 mock | 新数据源 |
|---|---|---|
| UserListPage | 硬编码 mockUsers | useQuery + MSW |
| BoardPage | 硬编码 mockTasks | useQuery + MSW |
| ProjectDetail | 内联 mock | useQuery + MSW |

### UI/API 不匹配清单

✅ 已修复的:
- UserCard: avatar → avatar_url
- TaskRow: priority 加映射

⚠️ 需要决策的:
- Board: author 名字渲染需要 API 支持(详情见上方)

### Verify
- tsc --noEmit: ✅
- vitest: ✅(N 个组件测试)
- 手动验证:dev server 启动正常,MSW 拦截生效

### 下一步
- 解决"需要决策"项(如需要 → 回 api-design)
- 否则可以并行启动 api-implement(后端实现)
```

---

## 严禁

1. ❌ 在 OpenAPI 不存在或全部 draft 时开工
2. ❌ 改 `frontend/src/api/types.ts`(机器生成,只能重新生成)
3. ❌ 修改 OpenAPI(发现需要改 → 停下报告)
4. ❌ 修改后端代码(还没轮到)
5. ❌ "顺手"美化 UI
6. ❌ 跳过类型检查
7. ❌ 隐藏 UI/API 不匹配
