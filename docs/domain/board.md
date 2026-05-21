---
status: confirmed
entity: Board
confirmed_at: 2026-05-21
---

# Board

## 一句话定义

论坛的版块(分区),是 Thread 的容器,由 moderator/admin 创建与维护。

## 字段

| 字段 | 类型 | 必填 | 默认 | 约束 | 含义 |
|---|---|---|---|---|---|
| id | uuid | ✅ | gen_random_uuid() | PK | 主键 |
| slug | text | ✅ | - | **UNIQUE(全局,含已软删)**, length 3-32, `^[a-z0-9-]+$` | URL 短标识(`/b/<slug>`),软删后仍占用,**不释放**(D3 对齐) |
| name | text | ✅ | - | length 1-50 | 显示名 |
| description | text | ❌ | NULL | length ≤ 500 | 版块说明 |
| sort_order | int | ✅ | 0 | -32768 ~ 32767 | 列表排序权重,越小越靠前 |
| is_archived | bool | ✅ | false | | 是否归档(只读) |
| thread_count | int | ✅ | 0 | ≥ 0 | 帖数(冗余,事件驱动) |
| created_at | timestamptz | ✅ | now() | | 创建时间 |
| updated_at | timestamptz | ✅ | now() | | 更新时间 |
| created_by | uuid | ✅ | - | FK→User.id | 创建者(必须 role IN ('moderator','admin')) |
| deleted_at | timestamptz | ❌ | NULL | | 软删时间戳 |

**PII 字段**:无

## 关系

- **has_many**:Thread(`board_id`)
- **belongs_to**:User(`created_by`)

## 状态机

归档状态由 `is_archived` 表达,与 `deleted_at` 正交:

```
   active ──archive (mod/admin)──► archived ──unarchive (mod/admin)──► active
```

(不使用 enum status,因状态空间仅两态)

## 不变量

- **I1**:`slug` 全局唯一(**含软删,永久冻结**)— 软删 Board 的 slug 不可被新 Board 复用
- **I2**:`is_archived=true` 时禁止新建 Thread(应用层)
- **I3**:`created_by` 关联的 User 在创建瞬间 `role IN ('moderator','admin')`(应用层校验,创建后 role 变化不回溯)
- **I4**:`deleted_at IS NOT NULL` 时其他字段不可改
- **I5**:`thread_count ≥ 0`

## 生命周期事件

- **on_create** → `board.created`(payload: board_id, created_by)
- **on_update** → `board.updated`(payload: board_id, changed_fields)
- **on_archive** → `board.archived`(payload: board_id, by)
- **on_unarchive** → `board.unarchived`(payload: board_id, by)
- **on_delete** → `board.deleted`(payload: board_id, by)— 软删

## 业务规则(领域级)

- **BR1**:Board 软删后,其下 Thread 不级联软删,但所有公开列表 API 默认按 `board.deleted_at IS NULL` 过滤
- **BR2**:`thread_count` 由 `thread.created` / `thread.deleted` 事件维护(最终一致),前端展示可接受 ≤ 1 分钟延迟
- **BR3**:仅 admin 可创建/软删 Board;moderator 可编辑/归档,不可创建/删除(D5 确认)

## 索引建议

- `UNIQUE(slug)` — 全局,含软删(永久冻结)
- `(sort_order ASC, created_at)` — 版块列表
- `(is_archived, sort_order)` — 过滤活跃版块

## 待确认

(全部已定型)

- ~~moderator 是否能创建 Board~~ → 不能,仅 admin(D5,BR3)
- ~~sort_order 拖拽重排~~ → v1 不做,直接编辑数值
- ~~slug 软删后复用~~ → **不允许**,全局唯一含软删(I1)

## 参考

- 关联 API:(待 api-design 阶段产出后填)
- 关联前端页面:(待 mock-align 阶段产出后填)
