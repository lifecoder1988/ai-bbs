---
status: confirmed
entity: Notification
confirmed_at: 2026-05-21
---

# Notification

## 一句话定义

发送给某个 User 的站内消息,记录"谁因何事触发了对你相关的动作"。

## 字段

| 字段 | 类型 | 必填 | 默认 | 约束 | 含义 |
|---|---|---|---|---|---|
| id | uuid | ✅ | gen_random_uuid() | PK | 主键 |
| recipient_id | uuid | ✅ | - | FK→User.id, NOT NULL | 收件人 |
| actor_id | uuid | ❌ | NULL | FK→User.id | 触发动作的 User;系统通知为 NULL |
| type | enum | ✅ | - | thread_reply / post_reply / mention / thread_locked / thread_hidden / board_archived / system | 通知类型 |
| target_type | enum | ✅ | - | thread / post / board / user / system | 关联对象类型 |
| target_id | uuid | ❌ | NULL | | 关联对象 id(`target_type='system'` 时为 NULL) |
| payload | jsonb | ✅ | '{}' | | 渲染所需冗余字段(thread_title 摘要、board_name、actor_username 等),避免前端回查 |
| read_at | timestamptz | ❌ | NULL | | 已读时间(NULL = 未读) |
| created_at | timestamptz | ✅ | now() | | 创建时间 |
| updated_at | timestamptz | ✅ | now() | | 更新时间 |

> **本实体显式偏离 CLAUDE.md 通用字段约定**(checklist B 要求声明):
> - **不设 `created_by`**:语义上由 `actor_id` 承担;系统通知本就没有 actor。
> - **不设 `deleted_at`**:通知不软删;`read_at` 非空后超过 90 天物理清理(见 BR2)。
> - 已在 `_index.md` 跨实体一致性章节中登记。

**PII 字段**:`payload` 中可能含 `actor_username`、`thread_title` 摘要等。具体 PII 评估按 payload 内字段处理。

## 关系

- **belongs_to**:User(`recipient_id`)— 收件人
- **belongs_to**:User(`actor_id`)— 可空,触发者
- **polymorphic 引用**:`target_type + target_id` → Thread / Post / Board / User(非数据库 FK,应用层校验存在性,允许目标后续被软删)

## 状态机

状态由 `read_at` 表达,无独立 status 字段:

```
   unread (read_at IS NULL) ──mark_read──► read (read_at = now())
```

**不支持"标记未读"回退**(简化设计,v1)。

## 不变量

- **I1**:`read_at IS NOT NULL` ⟺ 已读
- **I2**:`actor_id IS NOT NULL` 时 `recipient_id ≠ actor_id`(不通知自己)
- **I3**:`type='system'` ⟺ `actor_id IS NULL` 且 `target_type='system'` 且 `target_id IS NULL`
- **I4**:`type IN ('thread_reply','post_reply','mention')` 时 `actor_id IS NOT NULL`
- **I5**:`target_type` 与 `target_id` 同 NULL 同非 NULL(仅 `type='system'` 时同为 NULL)
- **I6**:同一 `(recipient_id, type, target_id, actor_id)` 在 1 小时窗口内最多 1 条(防刷)。**实现:DB 唯一索引**(见下"索引建议"),由数据库强保,应用层捕获冲突视为"已通知过,跳过"

## 生命周期事件

- **on_create** → `notification.created`(payload: notification_id, recipient_id, type)— 触发未读计数刷新
- **on_read** → `notification.read`(payload: notification_id, recipient_id)
- **on_bulk_read** → `notification.bulk_read`(payload: recipient_id, marked_count)
- **on_purge** → `notification.purged`(批量物理清理审计,见 BR2)

## 业务规则(领域级)

- **BR1**:通知不软删。用户可"全部标记已读",但物理记录保留至清理周期
- **BR2**:`read_at IS NOT NULL` 超过 90 天的通知由定时任务物理删除;未读保留无固定上限(运营可配置)
- **BR3**:单用户未读数无硬上限,前端默认显示最近 50 条(分页加载)
- **BR4**:收件人账号软删 / banned 后,其未来通知不再生成;历史通知保留供审计,且不再纳入收件箱列表
- **BR5**:目标对象(Thread/Post/Board/User)被软删后,Notification 记录保留,前端展示"[已删除]"占位(与 post.md BR3 一致)
- **BR6**:`type='mention'` 由 Post body 解析 `@username` 产出,见 post.md on_create

## 索引建议

- `(recipient_id, read_at NULLS FIRST, created_at DESC)` — 收件箱主查询(未读在前)
- `(recipient_id, created_at DESC)` — 全部消息
- `(read_at) WHERE read_at IS NOT NULL` — 90 天物理清理任务
- `(actor_id, created_at DESC)` — 反查"我引发的通知"(运营)
- **UNIQUE 索引(强保 I6)**:`UNIQUE(recipient_id, type, target_id, actor_id, date_trunc('hour', created_at))` — `target_id` 为 NULL 时(system 通知)由该列允许 NULL 的唯一索引语义自然不参与去重;PG 表达式索引可以直接落
  - 注:PG 默认 NULL ≠ NULL,意味着 system 通知不会被此索引去重 —— 这是期望行为(广播类通知不限频)

## 待确认

(全部已定型)

- ~~邮件 / Web Push 通道~~ → v1 仅站内(D10)
- ~~按 type 静音偏好~~ → v1 不做
- ~~"标记未读"回退~~ → v1 不做
- ~~I6 实现方式~~ → DB 唯一索引(见 I6 与索引建议)

## 参考

- 关联 API:(待 api-design 阶段产出后填)
- 关联前端页面:(待 mock-align 阶段产出后填)
