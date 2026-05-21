---
name: api-design
description: 阶段 2。基于已 confirmed 的领域模型,批量产出 OpenAPI 契约(openapi/openapi.yaml)+ 每个 API 的详细业务契约(docs/api-contracts/*.yaml)。不写代码,不写 mock。当用户说"设计 API"、"出接口契约"、"做 OpenAPI"时触发。前置条件:docs/domain/ 必须有 confirmed 实体。
---

# 阶段 2:API 契约设计

## 前置检查(skill 第一步)

执行任何操作前,**必须**先验证前置条件:

```bash
ls docs/domain/*.md
```

读每个文件的 front matter,确认 `status: confirmed`。如果有 draft 或没有领域文档:

```
❌ 无法开始 API 设计。

原因:以下领域实体还未 confirmed:
- docs/domain/user.md (draft)
- docs/domain/project.md (不存在)

请先调用 domain-design skill 完成领域建模。
```

**直接停止,不要"按猜测推进"。**

---

## 这个 skill 的唯一职责

基于已 confirmed 的领域模型,批量产出:

1. `openapi/openapi.yaml` — 标准 OpenAPI 3.1 契约(给工具用:mock server、契约测试、类型生成)
2. `docs/api-contracts/<operation_id>.yaml` — 每个 API 的详细业务契约(给 api-implement skill 用)

两套并行存在,各有用处:
- OpenAPI 适合机器(schemathesis 跑契约测试,orval 生成 client)
- 业务契约 yaml 适合 AI 实现(business_rules / side_effects / test_cases 全展开)

**不做:**
- ❌ 写后端实现代码(api-implement 的事)
- ❌ 写前端 mock(mock-align 的事)
- ❌ 改 docs/domain(那是 domain-design 的事)

---

## 工作流程

### 1. 读领域 + 列接口清单

读所有 `docs/domain/*.md`,基于实体推导出接口清单,**先和用户对齐范围**:

```
基于已 confirmed 的 3 个实体(User / Project / Task),我推导出 10 个 API:

【User】
1. POST   /auth/register       注册
2. POST   /auth/login          登录
3. GET    /users/me            当前用户

【Project】
4. POST   /projects            创建
5. GET    /projects            列表(我的)
6. GET    /projects/{id}       详情
7. PATCH  /projects/{id}       更新
8. DELETE /projects/{id}       软删

【Task】
9. POST   /projects/{pid}/tasks         创建任务
10. GET   /projects/{pid}/tasks         任务列表(看板)
11. GET   /tasks/{id}                   任务详情
12. PATCH /tasks/{id}                   更新任务(含状态切换)
13. DELETE /tasks/{id}                  软删
14. GET   /users/me/tasks               我的任务

可能但不确定:
- POST /auth/logout
- POST /auth/refresh-token
- 批量 API?

确认范围?
```

### 2. 读模板和例子

- view `openapi-template.yaml`(OpenAPI 框架)
- view `contract-template.yaml`(单接口业务契约模板)
- view `examples/createTask.contract.yaml`(范例)
- view `cross-api-checklist.md`(批量一致性检查)
- view 顶层 `CLAUDE.md` 的"全局约定"段(命名、错误信封、审计、可观测)

### 3. 批量产出

对每个 API:

1. 在 `openapi/openapi.yaml` 的 `paths.` 下加 entry
2. 在 `docs/api-contracts/<operation_id>.yaml` 创建详细业务契约,顶部:
   ```yaml
   status: draft
   confirmed_at: null
   implemented_at: null
   ```

共享的 schema(User、Project、Task 的 response shape)放到 `openapi/openapi.yaml` 的 `components.schemas.`。

### 4. 跨接口一致性自检

跑 `cross-api-checklist.md`。重点:

- 同字段类型/命名跨接口一致
- 错误码复用,不重新发明
- 分页风格统一
- 鉴权矩阵清晰
- OpenAPI 和业务契约 yaml 内容**一致**(schema 不冲突)

### 5. 输出总览 + 等批量 review

```
✅ 已通过批量一致性自检

## 已产出 N 个 API 契约

### 文件清单
- openapi/openapi.yaml                       (主契约,N 个 endpoint)
- docs/api-contracts/registerUser.yaml
- docs/api-contracts/loginUser.yaml
- ...

### 跨接口决策点

D1. **分页风格** → 所有列表接口
    建议:cursor-based, limit 上限 50
    
D2. **错误信封** → 所有错误响应
    建议:遵循 CLAUDE.md 全局约定(code/message/details/trace_id)
    
D3. **鉴权方案** → 所有非公开接口
    建议:Bearer + 401 if 无 token + ownership 在 schema 明写

### 待补充信息

| 文件 | 字段 | 问题 |
|---|---|---|
| registerUser.yaml | rate_limit | 注册接口限流策略? |
| ...

### 可能的遗漏

- POST /auth/logout 要不要?
- 批量更新任务状态(看板拖拽)需要批量 API 吗?
- 列表过滤参数(by status / by assignee)精度?

### Review 指引

- 看 openapi.yaml 拿全局视角
- 拍板 D1-D3
- 回答待补充
- 决定遗漏

回复批量改 / 全部确认 / 个别深入。
```

### 6. 处理 review,落 confirmed

全部确认 → 所有业务契约 yaml `status: confirmed`, openapi.yaml 不需要 status 字段(它是机器读的)

### 7. 提示下一步

```
✅ N 个 API 契约已 confirmed。
- openapi/openapi.yaml 可用于 mock server / 类型生成
- docs/api-contracts/*.yaml 是后端实现的详细契约

下一步选一:
- 调用 mock-align skill(把前端 mock 对齐到 openapi)
- 调用 api-implement skill(按契约批量实现后端)

通常推荐先 mock-align(成本低、能尽早发现 UI/API 不匹配)。
```

---

## OpenAPI vs 业务契约 yaml 的分工

| 内容 | OpenAPI | 业务契约 yaml |
|---|---|---|
| 路径、方法、参数 schema | ✅ | (引用 OpenAPI)|
| 响应 schema | ✅ | (引用 OpenAPI)|
| 错误响应结构 | ✅ | (引用 OpenAPI)|
| `business_rules` R1-Rn | ❌ | ✅ |
| `side_effects` | ❌ | ✅ |
| `test_cases` 5 类 | ❌ | ✅ |
| `idempotency` / `concurrency` 细节 | 部分(headers)| ✅ 完整 |
| `observability`(log_fields/metrics)| ❌ | ✅ |
| `do_not_touch` 文件清单 | ❌ | ✅ |

简言之:**结构契约在 OpenAPI,语义契约在业务 yaml。**

---

## 严禁

1. ❌ 在 docs/domain 未 confirmed 时开工
2. ❌ 创造领域模型里没有的字段(发现需要新字段 → 停下 → 提示走 domain-design 修订)
3. ❌ OpenAPI 和业务契约 yaml 字段不一致
4. ❌ 跳过"接口清单对齐"
5. ❌ 自己把 draft 改成 confirmed
6. ❌ 一次出一个接口(本 skill 专做批量)
7. ❌ 写实现代码或 mock
