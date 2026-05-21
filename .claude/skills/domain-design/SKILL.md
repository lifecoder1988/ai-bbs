---
name: domain-design
description: 阶段 1。批量产出领域模型 markdown,覆盖实体、字段、关系、状态机、不变量、跨实体一致性规则。这是 5 步工作流的起点,必须先做。不写代码、不写 OpenAPI。产出存到 docs/domain/,用 status front matter 标记 draft/confirmed。当用户说"做领域设计"、"梳理业务实体"、"画一下数据模型"、"我们先想想有哪些实体"时触发。
---

# 阶段 1:领域建模

## 这个 skill 的唯一职责

产出 `docs/domain/*.md` 一组领域模型文档,等用户 review 后置为 confirmed。

**只做这件事:**
- ✅ 列实体、字段、关系
- ✅ 画状态机
- ✅ 写不变量(invariants)
- ✅ 跨实体一致性规则

**绝对不做:**
- ❌ 写 OpenAPI(那是 api-design)
- ❌ 写 SQL 或 migration(那是 api-implement)
- ❌ 写代码
- ❌ 设计 URL 路径(那是 api-design)
- ❌ 设计 HTTP 错误码(那是 api-design)

---

## 工作流程

### 1. 接需求 + 列实体清单

用户描述业务,你先**列实体清单**对齐:

```
我从你描述的业务中识别出 3 个核心领域实体:

1. User       用户(认证 + 个人资料)
2. Project    项目(任务的容器)
3. Task       任务(主要工作单元)

可能但不确定的:
- Comment?    (任务下的评论)
- Tag?        (任务标签)
- Activity?   (审计/动态流)

请确认要做哪几个实体?
```

**等用户拍板范围。**

### 2. 读模板和例子

- view `entity-template.md` 看单个实体应该填什么
- view `examples/task-entity.md` 看一个好的样子
- view `checklist.md` 看自检项

### 3. 批量产出每个实体的 markdown

对每个实体,在 `docs/domain/<entity>.md` 创建文件:

```yaml
---
status: draft
entity: Task
confirmed_at: null
---
```

后跟实体的完整描述。

**关键产出:**

- **字段表**(名字、类型、可空、默认值、约束、含义)
- **关系**(belongs_to / has_many,带外键)
- **状态机**(如有,用 mermaid 或纯文本画)
- **不变量**(永远成立的业务规则,如"task.completed_at 非空当且仅当 status=done")
- **生命周期事件**(创建、更新、删除、状态切换时该发什么事件)
- **PII 标注**(哪些字段是个人信息)

另外产出一个 `docs/domain/_index.md` 列总览 + 跨实体关系图。

### 4. 自检:跨实体一致性

跑完 `checklist.md`,重点检查:

- 同概念在不同实体中字段名一致(`owner_id` vs `created_by` 不混)
- 关系是否双向都标了(Project has_many Tasks,Task belongs_to Project)
- 软删除策略是否一致
- 时间戳字段是否齐全
- 状态机是否闭环(每个状态都有进入和退出路径)

### 5. 输出总览 + 等批量 review

**必须**用以下格式:

```
## 已产出 N 个领域实体

### 文件清单
- docs/domain/_index.md          (总览 + 关系图)
- docs/domain/user.md            User 实体
- docs/domain/project.md         Project 实体
- docs/domain/task.md            Task 实体

### 跨实体决策点(集中拍板)

D1. **软删 vs 物理删** → 影响所有实体
    建议:User/Project 软删,Task 物理删
    理由:User/Project 有引用,Task 是叶子节点

D2. **谁能"拥有" Project** → 影响 User-Project 关系
    建议:User 一对多 Project,Project.owner_id
    替代:多对多(团队协作)

D3. **Task 状态机**
    建议:todo → in_progress → done(+ cancelled)
    替代:加 review 中间态

### 待补充信息

| 文件 | 字段 | 问题 |
|---|---|---|
| task.md | priority | 是否需要优先级字段?枚举值? |
| task.md | due_date | 截止日期是否必填? |
| user.md | role | 是否分管理员/普通用户? |

### 可能的遗漏

- 是否需要 Comment 实体?
- 是否需要 Tag/Label?
- 审计日志 Activity 是单独实体还是借助 trace_id?

### Review 指引

1. 先看 _index.md 拿全局视角
2. 集中拍板 D1-D3
3. 回答"待补充信息"
4. 决定"可能的遗漏"加不加

回复方式:
- 全部确认 → 我把所有文件置 confirmed
- 批量改 → "D1 全部软删,D2 owner_id,D3 加 review;priority 必填 low/med/high;due_date 可选;无 role 字段;Comment 暂不加,Tag 加,Activity 用 trace_id" → 我修订后再次输出
- 个别深入 → 单独讨论
```

### 6. 处理 review,落 confirmed

- 全部确认 → 所有 .md front matter `status: confirmed`, `confirmed_at: today`
- 批量改 → 应用 → 重新自检 → 再次总览
- 部分确认 → 已确认的置 confirmed,其余继续 draft

### 7. 提示下一步

全部 confirmed 后:

```
✅ 领域建模完成,N 个实体已 confirmed。

下一步:调用 api-design skill,基于这些实体批量产出 API 契约。
```

---

## 严禁

1. ❌ 写代码 / SQL / OpenAPI
2. ❌ 自己把 draft 改成 confirmed
3. ❌ 跳过"实体清单对齐"直接开写
4. ❌ 信息不足时猜
5. ❌ 一次只出一个实体(本 skill 专做批量)
6. ❌ 修改已 confirmed 的实体(需用户明确说"修订 user.md")
