---
status: confirmed
entity: Task
confirmed_at: 2026-05-21
---

# Task

## 一句话定义

项目下的一个待办工作单元,可被指派、有截止日期、有状态流转。

## 字段

| 字段 | 类型 | 必填 | 默认 | 约束 | 含义 |
|---|---|---|---|---|---|
| id | uuid | ✅ | gen_random_uuid() | PK | 主键 |
| project_id | uuid | ✅ | - | FK→Project.id, NOT NULL | 所属项目 |
| title | text | ✅ | - | length 1-200 | 标题 |
| description | text | ❌ | NULL | length ≤ 10000 | 详细描述(支持 markdown)|
| status | enum | ✅ | 'todo' | 见状态机 | 当前状态 |
| priority | enum | ✅ | 'medium' | low / medium / high | 优先级 |
| due_date | date | ❌ | NULL | | 截止日期 |
| assignee_id | uuid | ❌ | NULL | FK→User.id | 被指派人 |
| completed_at | timestamptz | ❌ | NULL | I1 | 完成时间 |
| created_at | timestamptz | ✅ | now() | | 创建时间 |
| updated_at | timestamptz | ✅ | now() | | 更新时间 |
| created_by | uuid | ✅ | - | FK→User.id | 创建者 |
| deleted_at | timestamptz | ❌ | NULL | | 软删时间戳 |

**PII 字段**:无(title/description 由用户自填,理论上可能含 PII,但不强制审查)

## 关系

- **belongs_to**:Project(`project_id`)
- **belongs_to**:User(`assignee_id`)— 可空
- **belongs_to**:User(`created_by`)— 审计

## 状态机

```
       ┌──────┐
       │ todo │ ◄────────────┐
       └──┬───┘              │
          │ 开始             │ 重开
          ▼                  │
   ┌────────────┐       ┌────┴───┐
   │ in_progress│──────►│ done   │
   └──────┬─────┘ 完成  └────────┘
          │
          │ 取消               (终态)
          ▼
       ┌──────────┐
       │ cancelled│  (终态)
       └──────────┘
```

**状态字段**:`status` enum `['todo', 'in_progress', 'done', 'cancelled']`

**状态切换规则**:

| from | to | 条件 |
|---|---|---|
| todo | in_progress | 任意用户(有 project 写权限)|
| in_progress | done | 任意用户;触发 I1 设置 completed_at |
| done | todo | 任意用户(重开);I1 清空 completed_at |
| todo / in_progress | cancelled | 任意用户;触发 cancelled_at(暂不存) |
| cancelled → * | 禁止 | 终态,需新建 task |

## 不变量

- **I1**: `status = 'done'` ⟺ `completed_at IS NOT NULL`
- **I2**: `assignee_id` 不能是已 deleted_at 的 User(应用层保证)
- **I3**: `deleted_at IS NOT NULL` 时所有字段不可再被修改(仅可被恢复或物理清理)
- **I4**: `due_date` 可以早于 `created_at`(用户可以补录过期任务,允许)

## 生命周期事件

- **on_create** → `task.created`(payload: task_id, project_id, created_by)
- **on_update** → `task.updated`(payload: task_id, changed_fields)
- **on_status_change** → `task.status_changed`(payload: task_id, from, to, by)
- **on_assign** → `task.assigned`(payload: task_id, assignee_id, by)
- **on_delete** → `task.deleted`(payload: task_id, by)— 软删触发

## 业务规则(领域级)

- **BR1**: 当 Project 被软删时,其下 Task 不级联软删,但在所有列表 API 默认过滤
- **BR2**: 任务 assignee 必须是 Project 成员(Project 成员体系本身在 v1 不实现,v1 默认所有用户均可被指派)
- **BR3**: 已 `cancelled` 的任务不可被修改任何字段(仅审计字段除外)

## 索引建议

- `(project_id, status, created_at DESC)` — 看板按状态分组、按时间排
- `(assignee_id, status)` — "我的任务"列表
- `(project_id, due_date)` — 按截止日期排
- 软删兼容:大部分查询带 `WHERE deleted_at IS NULL`

## 待确认

- ~~是否需要 priority?~~ → 确认:需要,低/中/高
- ~~是否需要 due_date?~~ → 确认:可选字段
- 是否需要 task 排序字段(手动拖拽顺序)?→ v1 暂不做

## 参考

- 关联 API(api-design 后填):createTask, getTask, updateTask, listTasks, deleteTask, changeTaskStatus
- 关联前端页面(mock-align 后填):/projects/:id/board, /tasks/:id
