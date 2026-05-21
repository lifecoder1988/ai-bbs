---
status: draft           # draft | confirmed
entity: <EntityName>
confirmed_at: null
---

# <EntityName>

## 一句话定义

<这个实体是什么?用一句话回答。>

## 字段

| 字段 | 类型 | 必填 | 默认 | 约束 | 含义 |
|---|---|---|---|---|---|
| id | uuid | ✅ | gen_random_uuid() | PK | 主键 |
| ... | ... | ... | ... | ... | ... |
| created_at | timestamptz | ✅ | now() | | 创建时间 |
| updated_at | timestamptz | ✅ | now() | | 最后更新 |
| created_by | uuid | ✅ | - | FK→User.id | 审计 |
| deleted_at | timestamptz | ❌ | NULL | | 软删时间戳 |

**PII 字段**:<列出含个人信息的字段,如 email/name/phone>

## 关系

- **belongs_to**:<父实体,FK 字段>
- **has_many**:<子实体,反向关系>
- **many_to_many**:<通过哪个关联表>

## 状态机(如适用)

```
       ┌─────┐
       │ <s1> │
       └──┬──┘
          │ <动作 / 事件>
          ▼
       ┌─────┐
       │ <s2> │
       └──┬──┘
   ...
```

**状态字段**:`status` enum [...]

**状态切换规则**:
- s1 → s2:<条件>
- s2 → s3:<条件>

## 不变量(invariants)

永远必须成立的约束(数据库层 + 应用层):

- I1: <如:status='done' 当且仅当 completed_at 非空>
- I2: <如:同一 user 下 name 唯一>
- I3: <如:deleted_at 非空时不可再修改其他字段>

## 生命周期事件

- **on_create**:<发什么事件 / 触发什么>
- **on_update**:<...>
- **on_status_change**:<...>
- **on_delete**:<...>

## 业务规则(领域级,跨多个 API 共享)

- BR1: <如:Project 软删后,其下所有 Task 自动隐藏>
- BR2: <...>

## 索引建议(给 api-implement 参考)

- `(created_by, created_at DESC)` 用于列表
- `(status, due_date)` 用于看板查询
- `UNIQUE(name) WHERE deleted_at IS NULL` 软删兼容唯一

## 待确认

- <如:是否需要 priority 字段?>
- <如:status 是否需要"review"中间态?>

## 参考

- 关联 API:<待 api-design 阶段产出后填>
- 关联前端页面:<待 mock-align 阶段确定>
