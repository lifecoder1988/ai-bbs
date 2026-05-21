---
status: confirmed
entity: Post
confirmed_at: 2026-05-21
---

# Post

## 一句话定义

主题帖(Thread)下的回帖,可引用另一条 Post 形成 quote(扁平展示,非递归楼中楼)。

## 字段

| 字段 | 类型 | 必填 | 默认 | 约束 | 含义 |
|---|---|---|---|---|---|
| id | uuid | ✅ | gen_random_uuid() | PK | 主键 |
| thread_id | uuid | ✅ | - | FK→Thread.id, NOT NULL | 所属主题帖 |
| parent_post_id | uuid | ❌ | NULL | FK→Post.id | 被引用的回帖(quote) |
| body | text | ✅ | - | length 1-20000 | 内容(markdown) |
| status | enum | ✅ | 'visible' | visible / hidden | 可见性 |
| created_at | timestamptz | ✅ | now() | | 创建时间 |
| updated_at | timestamptz | ✅ | now() | | 更新时间 |
| created_by | uuid | ✅ | - | FK→User.id | 作者 |
| deleted_at | timestamptz | ❌ | NULL | | 软删时间戳 |

注:**Post.created_by 即作者**,不另设 `author_id`(与 Thread 同)。

**PII 字段**:无强标(body 用户自填)

## 关系

- **belongs_to**:Thread(`thread_id`)
- **belongs_to**:User(`created_by`)— 作者
- **belongs_to**:Post(`parent_post_id`)— 可空,quote 引用
- **触发**:Notification(作为 `target_type='post'`,见 notification.md)

## 状态机

```
   visible ──hide (author/mod/admin)──► hidden ──unhide (mod/admin)──► visible
```

**状态字段**:`status` enum `['visible', 'hidden']`

| from | to | 条件 |
|---|---|---|
| visible | hidden | author 本人 或 moderator/admin |
| hidden | visible | moderator/admin |

`deleted_at` 与 `status` 正交。

## 不变量

- **I1**:`thread.status='locked'` 或 `thread.deleted_at IS NOT NULL` 时不可新建 Post(应用层)
- **I2**:`parent_post_id` 引用的 Post 必须与本 Post 同 `thread_id`(应用层 + 可选数据库 trigger)
- **I3**:`parent_post_id` 不形成"链式 quote"——quote 是扁平的,parent_post 自己可以有 parent,但前端不递归显示
- **I4**:`status='hidden'` 时仅 author / moderator / admin 可读
- **I5**:`deleted_at IS NOT NULL` 时其他字段不可改(审计字段除外)
- **I6**:Post 创建后不可改 `thread_id` 与 `parent_post_id`(仅允许改 `body` / `status`)
- **I7**:body 仅 author 可改;`status` 切换 author 与 moderator/admin 皆可
- **I8**:单条 Post body 内 `@mention` 上限 10 个(超出截断,应用层)

## 生命周期事件

- **on_create** → `post.created`(payload: post_id, thread_id, created_by, parent_post_id)
  - 触发通知 → `notification(type='thread_reply')` 给 `thread.created_by`(若 ≠ 自己)
  - 触发通知 → `notification(type='post_reply')` 给 `parent_post.created_by`(若 ≠ 自己 且 `parent_post_id` 非空)
  - 触发通知 → `notification(type='mention')` 给 body 中解析到的 `@username` 列表(去重后 ≠ 自己)
  - 通知触发顺序:thread_reply → post_reply → mention,同时 I6 去重(见 notification.md)
- **on_update** → `post.updated`(payload: post_id, changed_fields)
- **on_status_change** → `post.status_changed`(payload: post_id, from, to, by)
- **on_delete** → `post.deleted`(软删,触发 Thread 计数更新)

## 业务规则(领域级)

- **BR1**:软删 Post 后,`parent_post_id` 关系保留(quote 链不断);前端展示"[已删除]"占位
- **BR2**:`@mention` 解析仅匹配 `User.username` 中存在且 `deleted_at IS NULL AND status='active'` 的用户;不匹配的 `@text` 当普通文本展示
- **BR3**:Post 软删 / status=hidden 时,触发的历史 Notification 保留,但前端展示其 target 摘要为"[已删除]"或"[已隐藏]"
- **BR4**:同一 author 对同一 thread 高频发帖的限流(防灌水)由 API 层 rate limit 处理,不在领域内不变量

## 索引建议

- `(thread_id, created_at) WHERE deleted_at IS NULL` — 主题帖回帖列表(主查询)
- `(created_by, created_at DESC) WHERE deleted_at IS NULL` — "我的回帖"
- `(parent_post_id) WHERE parent_post_id IS NOT NULL` — 反查 quote 我的回帖

## 待确认

(全部已定型,见上方约束)

- ~~reaction / revision~~ → v1 不做
- ~~@mention 上限~~ → 10/条,应用层截断(I8)
- ~~parent_post_id 同 thread 校验~~ → 应用层(I2,留 api-implement 决定具体实现位置)

## 参考

- 关联 API:(待 api-design 阶段产出后填)
- 关联前端页面:(待 mock-align 阶段产出后填)
