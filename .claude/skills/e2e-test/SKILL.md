---
name: e2e-test
description: 阶段 5b。写 Playwright 端到端测试,覆盖关键用户旅程。基于已 implemented 的 API。当用户说"写 E2E 测试"、"端到端测试"、"playwright"时触发。
---

# 阶段 5b:端到端测试

## 前置检查

- 大部分核心 API status=implemented
- frontend-wire 已切换完成(本地能跑通真接口)
- 有 playwright 配置(如无,询问是否安装)

---

## 工作流程

### 1. 推导关键用户旅程

E2E 不测每个 endpoint,测**用户故事**。基于领域 + API 推导:

```
用户旅程清单:

J1. 新用户注册 → 创建第一个项目 → 添加任务
J2. 老用户登录 → 看板查看任务 → 拖动状态
J3. 创建任务时填错字段 → 看见错误提示
J4. 软删项目 → 列表不再出现
J5. 鉴权过期 → 自动跳登录
J6. 同时打开两个 tab 改同一任务 → 后改的拿到 409

这 6 个旅程是否覆盖足够?要不要加?要不要减?
```

等用户确认旅程范围。

### 2. 读模板

- view `journey-template.spec.ts`
- view `examples/journey-create-task.spec.ts`

### 3. 写测试

每个旅程一个 spec 文件,文件头注明覆盖的 API:

```ts
/**
 * @journey J1 新用户注册 → 创建项目 → 添加任务
 * @covers registerUser, loginUser, createProject, listProjects, createTask, listTasks
 */
import { test, expect } from '@playwright/test'

test('J1: new user registers and adds first task', async ({ page }) => {
  // 1. 注册
  await page.goto('/register')
  await page.fill('[name=email]', 'newuser@example.com')
  // ...

  // 2. 创建项目
  // ...

  // 3. 添加任务
  // ...

  // 关键断言
  await expect(page.getByText('我的第一个任务')).toBeVisible()
})
```

**原则**:
- 用真后端 + 真浏览器(不要 MSW)
- 每个测试独立,用前置 setup 准备数据(或调 fixture)
- 每次清理状态(用 `beforeEach` 重置 DB,或用唯一前缀避免冲突)
- 不测 UI 细节(那是组件测试的事),只测"路径走通"和"关键断言成立"

### 4. CI 接入

`Makefile` 加:

```make
e2e:
	cd frontend && npx playwright test
```

### 5. 输出总结

```markdown
## E2E 测试总结

### 覆盖的旅程
| Journey | spec 文件 | 覆盖 operation_id |
|---|---|---|
| J1 新用户首次使用 | journeys/01-new-user.spec.ts | registerUser, createProject, createTask |
| J2 老用户看板 | journeys/02-board.spec.ts | loginUser, listProjects, listTasks, updateTask |
| ...

### 测试结果
```
$ make e2e
✅ 6 passed in 38s
```

### 覆盖矩阵

| operation_id | 单元测试 | 契约测试 | E2E |
|---|---|---|---|
| registerUser | ✅ | ✅ | ✅ J1 |
| createTask | ✅ | ✅ | ✅ J1 |
| ...

### 未覆盖的 API(只有单元 + 契约,无 E2E)
- deleteProject(没有对应用户旅程,补 J7?)
- bulkUpdateTasks(同上)

建议:是否需要补 E2E 旅程覆盖这些?
```

---

## 严禁

1. ❌ 在 E2E 里用 MSW(必须真后端)
2. ❌ 测试相互依赖(后一个依赖前一个的副作用)
3. ❌ 没有清理副作用(留下测试数据污染下次)
4. ❌ 测 UI 细节(颜色、间距,那是组件测试)
5. ❌ 跳过 cleanup
