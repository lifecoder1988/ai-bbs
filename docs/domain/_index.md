---
status: confirmed
entity: _index
confirmed_at: 2026-05-21
---

# BBS 领域模型总览

## 实体清单

| # | 实体 | 一句话 | 状态文件 |
|---|---|---|---|
| 1 | User | 注册用户,认证与内容创作 | [user.md](./user.md) |
| 2 | Board | 论坛版块,Thread 的容器 | [board.md](./board.md) |
| 3 | Thread | 主题帖 | [thread.md](./thread.md) |
| 4 | Post | 回帖(可 quote) | [post.md](./post.md) |
| 5 | Tag | 跨版块标签 | [tag.md](./tag.md) |
| 6 | Notification | 站内通知 | [notification.md](./notification.md) |

> **ThreadTag**(Thread-Tag 关联表)定义在 thread.md / tag.md,作为多对多关系存在,不视为独立领域实体。

## 关系图

```
                          ┌────────────────┐
                          │      User      │
                          └────┬───────────┘
            创建 / 作者 / 收件人 / 触发者 / 自引用 created_by
       ┌────────────┬─────────┼──────────────┬──────────────────────────┐
       ▼            ▼         ▼              ▼                          ▼
   ┌────────┐  ┌────────┐  ┌────────┐  ┌────────────────┐         (self-FK)
   │ Board  │  │ Thread │  │  Post  │  │ Notification   │
   └───┬────┘  └───┬────┘  └───┬────┘  └────────────────┘
       │ has_many  │ has_many  │
       └──────────►│           │ (parent_post_id 自引用 quote,可空)
                   │ ▲         │
                   │ │ M:N     │
                   │ │ through │
                   │ │ thread_tag
                   ▼ │         │
              ┌─────────┐      │
              │   Tag   │      │
              └─────────┘      │
                               │
   Notification ◄──────────────┘
   target polymorphic → Thread / Post / Board / User / system
   actor_id (User, nullable) / recipient_id (User)
```

## 通用约定

### 主键 / 时间戳 / 审计字段

所有实体(Notification 除外)统一字段:

- `id` uuid PK,`gen_random_uuid()`
- `created_at`, `updated_at` `timestamptz`,默认 `now()`
- `created_by` uuid FK→User.id(User 自身可空,见 user.md)
- `deleted_at` timestamptz(软删,默认 NULL)

**Notification 显式例外**:
- 不设 `created_by`:`actor_id` 承担创建者语义;系统通知无 actor
- 不设 `deleted_at`:不软删,已读后 90 天物理清理
- 详见 notification.md

### 命名一致性

- FK 字段统一 `<role>_id` 后缀:`board_id` / `thread_id` / `parent_post_id` / `recipient_id` / `actor_id` / `tag_id`
- 审计创建者统一 `created_by`(uuid → User.id)
- Thread / Post 的"作者"在语义与字段上**就是 `created_by`**,不另设 `author_id`(避免双字段同义)

### 软删策略

- 通用:`deleted_at` 软删,**不级联**至子级(子级在公开列表 API 按祖先 deleted_at 过滤,见 X-BR1)
- **唯一约束分两档**(D3):
  - **永久冻结**(全局 UNIQUE,含软删):`user.username`、`user.email`、`board.slug` — 软删后不可被新记录复用,保护身份与 URL 永续指向
  - **partial UNIQUE WHERE deleted_at IS NULL**:`tag.slug` — 标签语义偏分类,允许复用
- Notification:物理删除 + 已读 90d 清理

### 时间戳类型

统一 `timestamptz`(PostgreSQL 带时区时间戳)。

### 状态枚举

- User:`status` enum [active, suspended, banned](生命周期 + role 正交)
- Board:无 enum;`is_archived bool` + `deleted_at` 表达
- Thread:`status` enum [draft, open, locked, hidden](draft 仅 author/mod/admin 可见,publish 单向到 open)
- Post:`status` enum [visible, hidden]
- Tag:无 status,仅 `deleted_at`
- Notification:无 status,由 `read_at` 表达已读

### 计数字段(事件驱动最终一致)

| 字段 | 维护事件 | 一致性窗口 |
|---|---|---|
| `Board.thread_count` | thread.created (status=open) / thread.published (draft→open) / thread.deleted (原非 draft) | ≤ 1 分钟 |
| `Thread.post_count` | post.created / post.deleted | ≤ 1 分钟 |
| `Thread.last_post_at` | post.created / post.deleted | ≤ 1 分钟 |
| `Thread.view_count` | 异步累加(批量) | ≤ 1 分钟 |
| `Tag.usage_count` | thread.tagged / thread.untagged / thread.deleted | ≤ 1 分钟 |

## 跨实体业务规则(X-BR)

- **X-BR1 软删过滤**:父级软删不级联子级。所有公开列表 API 默认按祖先链 `deleted_at IS NULL` 过滤:
  - User 软删 → 该 user 的 Thread/Post/Tag 在公开列表正常显示,但作者名替换为"[已注销]"
  - Board 软删 → 该 board 的 Thread 在公开列表过滤
  - Thread 软删 → 该 thread 的 Post 在公开列表过滤
- **X-BR2 通知不传递删除信号**:Thread / Post / Board / User 软删/隐藏后,历史 Notification 保留指向,前端展示"[已删除]"或"[已隐藏]"
- **X-BR3 权限分层**:
  - **公开读**:所有 `deleted_at IS NULL` 且 `status` 非 hidden 的内容
  - **写**(发 Thread/Post、加 Tag、标记通知已读、自助修改个人资料):`User.status='active' AND deleted_at IS NULL`
  - **内容管理**(Thread 锁定/隐藏、Tag 改名/删、Post 隐藏):moderator/admin
  - **用户与版块管理**(创建/删除 Board、banning user、role 调整):admin
- **X-BR4 审计字段一致**:写动作的审计日志(CLAUDE.md 全局约定的 `actor_id, target_id, action, changed_fields, ip, user_agent, trace_id`)与 Notification 的 `actor_id` 同语义、同来源(都指向"动作发起人")
- **X-BR5 mention 解析**:`@username` 仅匹配 `User.username` 中存在、`deleted_at IS NULL`、`status='active'` 的用户;Post body 引用见 post.md BR2

## 设计假设(已在 entity 文件中落定,此处汇总)

1. **唯一 admin/owner 概念**:role 体系是 user/moderator/admin 三档,不引入 per-board moderator(moderator 跨全站,简化 v1 权限)
2. **Tag 自由创建**:任意 active user 可创建,moderator/admin 才能改/删(tag.md BR1+BR2)
3. **Quote 扁平**:Post 支持 `parent_post_id` 引用,但前端不递归显示楼中楼
4. **Notification 仅站内**:不实现邮件/推送通道
5. **不级联软删**:见 X-BR1
6. **Thread 有 draft;无 revision**:Thread 可存草稿(`status=draft`,单向 publish 到 open);Thread/Post 无编辑历史
7. **永久身份**:user.username / user.email / board.slug 软删后**永久冻结**,新记录不可复用(D3,见上"软删策略")
8. **admin 可被 ban**:最后一个 active admin 不可被降级/软删,但**允许被 ban**(运营兜底,user.md I6+BR5)
9. **Notification 去重由 DB 强保**:同 `(recipient, type, target, actor, hour)` 唯一索引(notification.md I6)

## 不在 v1 范围(可能的遗漏)

以下实体/能力在本次设计中**未建模**,留待后续版本评估:

- Vote / Reaction(点赞 / emoji 反应)
- Report(用户举报内容)
- BoardSubscription / ThreadFollow(订阅关注与按订阅推送)
- PerBoardModerator(细粒度版主)
- Session / RefreshToken(鉴权 token 持久化,api-design 阶段决定是否需要独立表)
- PasswordResetRequest / EmailVerification(账号生命周期辅助)
- Attachment(图片 / 文件上传)
- Category(版块上层分组)
- Revision(Thread/Post 编辑历史)
- Draft(草稿)
