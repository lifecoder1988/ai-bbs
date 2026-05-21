---
status: confirmed
entity: Tag
confirmed_at: 2026-05-21
---

# Tag

## 一句话定义

贴在 Thread 上的标签,跨版块共享,供分类与检索。

## 字段

| 字段 | 类型 | 必填 | 默认 | 约束 | 含义 |
|---|---|---|---|---|---|
| id | uuid | ✅ | gen_random_uuid() | PK | 主键 |
| slug | text | ✅ | - | UNIQUE WHERE deleted_at IS NULL, length 2-32, `^[a-z0-9-]+$` | URL 短标识 |
| name | text | ✅ | - | length 1-50 | 显示名 |
| description | text | ❌ | NULL | length ≤ 200 | 说明 |
| usage_count | int | ✅ | 0 | ≥ 0 | 被使用次数(冗余,事件驱动) |
| created_at | timestamptz | ✅ | now() | | 创建时间 |
| updated_at | timestamptz | ✅ | now() | | 更新时间 |
| created_by | uuid | ✅ | - | FK→User.id | 创建者 |
| deleted_at | timestamptz | ❌ | NULL | | 软删时间戳 |

**PII 字段**:无

## 关系

- **belongs_to**:User(`created_by`)
- **many_to_many**:Thread(through `thread_tag`,定义见 thread.md)

## 状态机

无显式 status 字段;`deleted_at` 软删即"下线"态。

## 不变量

- **I1**:`slug` 全局唯一(WHERE `deleted_at IS NULL`)
- **I2**:`usage_count` = COUNT(*) FROM `thread_tag` JOIN `thread` ON `thread.id = thread_tag.thread_id` WHERE `thread_tag.tag_id = this.id AND thread.deleted_at IS NULL`(最终一致,事件驱动)
- **I3**:Tag 软删后,`thread_tag` 关联保留供审计;但所有公开列表 API 默认按 `tag.deleted_at IS NULL` 过滤,等同于"卸下所有 Thread"
- **I4**:`usage_count ≥ 0`

## 生命周期事件

- **on_create** → `tag.created`(payload: tag_id, slug, created_by)
- **on_update** → `tag.updated`(payload: tag_id, changed_fields)
- **on_attach_to_thread** → `thread.tagged`(payload: thread_id, tag_id, by)— 见 thread.md
- **on_detach_from_thread** → `thread.untagged`
- **on_delete** → `tag.deleted`(软删)

## 业务规则(领域级)

- **BR1**:任意 `status='active' AND deleted_at IS NULL` 的 User 可创建新 Tag(无审核)
- **BR2**:`name` / `slug` / `description` 的修改与软删仅 moderator/admin 可执行(防滥用与避免歧义)
- **BR3**:单个 Thread 最多挂 5 个 Tag(与 thread.md I6 一致)

## 索引建议

- `UNIQUE(slug) WHERE deleted_at IS NULL`
- `(usage_count DESC) WHERE deleted_at IS NULL` — 热门标签
- `(created_at DESC) WHERE deleted_at IS NULL` — 最新标签

## 待确认

(全部已定型)

- ~~颜色 / 图标 / 别名合并~~ → v1 不做
- ~~自由创建 vs 限定列表~~ → 自由创建(BR1)

## 参考

- 关联 API:(待 api-design 阶段产出后填)
- 关联前端页面:(待 mock-align 阶段产出后填)
