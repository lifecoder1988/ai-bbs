---
status: confirmed
entity: Thread
confirmed_at: 2026-05-21
---

# Thread

## 一句话定义

版块(Board)下的主题帖,由用户发布,可被回帖、加 Tag、置顶、锁定、隐藏。

## 字段

| 字段 | 类型 | 必填 | 默认 | 约束 | 含义 |
|---|---|---|---|---|---|
| id | uuid | ✅ | gen_random_uuid() | PK | 主键 |
| board_id | uuid | ✅ | - | FK→Board.id, NOT NULL | 所属版块 |
| title | text | ✅ | - | length 1-200 | 标题 |
| body | text | ✅ | - | length 1-50000 | 正文(markdown) |
| status | enum | ✅ | 'open' | draft / open / locked / hidden | 帖子状态(创建时可指定 draft 存草稿,默认 open 立即发布) |
| is_pinned | bool | ✅ | false | | 是否在版块内置顶 |
| post_count | int | ✅ | 0 | ≥ 0 | 回帖数(冗余,事件驱动) |
| view_count | int | ✅ | 0 | ≥ 0 | 浏览数(异步累加) |
| last_post_at | timestamptz | ❌ | NULL | | 最后一次回帖时间(排序用) |
| created_at | timestamptz | ✅ | now() | | 创建时间 |
| updated_at | timestamptz | ✅ | now() | | 更新时间 |
| created_by | uuid | ✅ | - | FK→User.id | 作者(语义上即"author") |
| deleted_at | timestamptz | ❌ | NULL | | 软删时间戳 |

注:**Thread.created_by 即作者**,本表不另设 `author_id`(保持命名一致)。

**PII 字段**:无强标(title/body 由用户自填,理论上可能含 PII,不强制审查)

## 关系

- **belongs_to**:Board(`board_id`)
- **belongs_to**:User(`created_by`)— 作者
- **has_many**:Post(反向 `post.thread_id`)
- **many_to_many**:Tag(through 关联表 `thread_tag`)

> **ThreadTag 关联表**(不作为独立领域实体):字段 `thread_id`, `tag_id`, `created_at`,PK `(thread_id, tag_id)`,两个 FK。

## 状态机

```
   ┌────────┐ publish (author)   ┌────────┐ lock (mod/admin)   ┌──────────┐
   │ draft  │ ─────────────────► │ open   │ ──────────────────►│ locked   │
   └────────┘                    └───┬────┘ unlock (mod/admin) └────┬─────┘
   (仅 author/mod/admin 可读)        │ ◄──────────────────────────  │
                                     │                              │
                                     │ hide (author/mod/admin)      │ hide
                                     ▼                              ▼
                            ┌─────────┐ unhide (mod/admin)
                            │ hidden  │ ──────────────────────────► open
                            └─────────┘
```

**状态字段**:`status` enum `['draft', 'open', 'locked', 'hidden']`

**状态切换规则**:

| from | to | 条件 |
|---|---|---|
| (创建) | draft | author(显式指定) |
| (创建) | open | author(默认,立即发布) |
| draft | open | author 本人(publish);**单向,open 不可回 draft** |
| open | locked | moderator/admin |
| locked | open | moderator/admin |
| open / locked | hidden | author 本人 或 moderator/admin |
| hidden | open | moderator/admin |
| draft → locked / hidden | 禁止 | 必须先 publish 进 open |

`deleted_at` 与 `status` 正交。draft 不能软删时复活——若 draft 被软删则物理意义上等同丢弃。

## 不变量

- **I1**:`status IN ('draft','locked')` 时禁止新建 Post(应用层)
- **I2**:`status IN ('draft','hidden')` 时,本 Thread 及其下所有 Post 仅 author / moderator / admin 可读
- **I3**:`post_count` = COUNT(*) FROM `post` WHERE `thread_id = this.id AND deleted_at IS NULL`(最终一致,事件驱动)
- **I4**:`last_post_at` = MAX(`post.created_at`) WHERE `thread_id = this.id AND deleted_at IS NULL`;无回帖时为 NULL(最终一致)
- **I5**:`deleted_at IS NOT NULL` 时其他字段不可改(审计字段除外)
- **I6**:单个 Thread 最多挂 5 个 Tag(应用层,与 tag.md BR3 一致)
- **I7**:title/body 仅 author 或 moderator/admin 可改;`status` 切换与 `is_pinned` 仅 moderator/admin(`draft → open` publish 例外,author 自己可做)
- **I8**:`board_id` 创建后不可改(不支持迁帖,v1 范围)
- **I9**:`status='draft'` 的 Thread **不计入** `Board.thread_count`,不出现在版块公开列表,不能加 Tag,不能被 pin
- **I10**:`is_pinned` 仅在 `status='open'` 时有效;状态切到非 open 时 `is_pinned` 自动重置为 false

- **on_create** → `thread.created`(payload: thread_id, board_id, created_by, status)— status 可能为 draft 或 open
- **on_publish** → `thread.published`(payload: thread_id, board_id)— **draft → open 专用**,触发 Board.thread_count + 1 与公开可见
- **on_update** → `thread.updated`(payload: thread_id, changed_fields)
- **on_status_change** → `thread.status_changed`(payload: thread_id, from, to, by)— 包含 publish,但 publish 单独发 thread.published 便于订阅
- **on_pin / on_unpin** → `thread.pinned` / `thread.unpinned`
- **on_tag / on_untag** → `thread.tagged` / `thread.untagged`(payload: thread_id, tag_id, by)
- **on_delete** → `thread.deleted`(软删)
- **(内部)on_new_post** → 更新 `last_post_at` + `post_count`

## 业务规则(领域级)

- **BR1**:Thread 软删后,其下 Post 不级联软删,但列表 API 默认按 `thread.deleted_at IS NULL` 过滤
- **BR2**:`is_pinned=true` 的 Thread 在版块列表中固定排在最前;同为 pinned 的内部按 `last_post_at DESC` 排
- **BR3**:`view_count` 累加可批量异步,允许 ≤ 1 分钟延迟,不参与不变量
- **BR4**:`status='hidden'` 不通知作者(运营动作通常已经沟通);`status='locked'` 触发 Notification 通知 author(见 notification.md type=`thread_locked`)
- **BR5**:`Board.thread_count` 维护规则:仅计 `status != 'draft' AND deleted_at IS NULL` 的 Thread。事件触发点:`thread.created`(若初创 status=open)+ `thread.published`(draft→open)+ `thread.deleted`(若原 status != draft)各 +1 / -1
- **BR6**:`draft` 状态的 Thread 也可被 author 软删(此时不触发 Board.thread_count 变化);author 可在 draft 状态多次修改 title/body 直到 publish

## 索引建议

- `(board_id, is_pinned DESC, last_post_at DESC NULLS LAST, created_at DESC) WHERE deleted_at IS NULL AND status != 'draft'` — 版块公开帖列表(主查询)
- `(created_by, status, created_at DESC) WHERE deleted_at IS NULL` — "我的主题"(含 draft)
- `(status) WHERE deleted_at IS NULL` — 运营后台
- ThreadTag:`(tag_id, thread_id)` 复合 PK 已覆盖 + `(thread_id)` 反向

## 待确认

(全部已定型)

- ~~`draft` 状态~~ → **做**,enum 加 draft(D6,状态机已含)
- ~~revision 编辑历史~~ → v1 不做(与 post.md 对齐)
- ~~view_count 1h 去重~~ → v1 不做,简单累加(D13)
- ~~迁帖~~ → v1 不支持(D12,I8)

## 参考

- 关联 API:(待 api-design 阶段产出后填)
- 关联前端页面:(待 mock-align 阶段产出后填)
