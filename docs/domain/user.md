---
status: confirmed
entity: User
confirmed_at: 2026-05-21
---

# User

## 一句话定义

论坛的注册用户,负责认证、创作内容(Thread / Post / Tag)与接收站内通知。

## 字段

| 字段 | 类型 | 必填 | 默认 | 约束 | 含义 |
|---|---|---|---|---|---|
| id | uuid | ✅ | gen_random_uuid() | PK | 主键 |
| username | text | ✅ | - | **UNIQUE(全局,含软删)**, length 3-32, `^[a-zA-Z0-9_]+$` | 登录名,创建后不可改;软删后**永久冻结**,不释放(D3) |
| email | text | ✅ | - | **UNIQUE(全局,含软删)**, RFC 5322 | 邮箱;软删后**永久冻结**,不释放(D3) |
| password_hash | text | ✅ | - | bcrypt/argon2 输出 | 密码哈希(应用层不允许读出原文) |
| display_name | text | ✅ | 同 username | length 1-50 | 展示名(可改) |
| avatar_url | text | ❌ | NULL | length ≤ 500 | 头像 URL |
| bio | text | ❌ | NULL | length ≤ 500 | 简介 |
| role | enum | ✅ | 'user' | user / moderator / admin | 角色 |
| status | enum | ✅ | 'active' | active / suspended / banned | 账号状态 |
| last_login_at | timestamptz | ❌ | NULL | | 最近登录时间 |
| created_at | timestamptz | ✅ | now() | | 创建时间 |
| updated_at | timestamptz | ✅ | now() | | 更新时间 |
| created_by | uuid | ❌ | NULL | FK→User.id | 自助注册为 NULL,管理员创建为该管理员 ID |
| deleted_at | timestamptz | ❌ | NULL | | 软删时间戳 |

**PII 字段**:`email`, `display_name`, `avatar_url`, `bio`, `last_login_at`(IP 不入此表,由审计日志承载)

## 关系

- **has_many**:Board(通过 `created_by`,实际仅 moderator/admin 创建)
- **has_many**:Thread(`created_by` = 作者)
- **has_many**:Post(`created_by` = 作者)
- **has_many**:Notification(作为 `recipient_id`)
- **has_many**:Notification(作为 `actor_id`)
- **self-FK**:`created_by → User.id`

## 状态机

```
   ┌──────────┐ suspend (mod)   ┌────────────┐ unsuspend (mod)
   │ active   │ ──────────────► │ suspended  │ ──────────────► active
   └────┬─────┘                 └──────┬─────┘
        │ ban (admin)                  │ ban (admin)
        ▼                              ▼
                  ┌──────────┐
                  │ banned   │  (终态,需 admin 手动恢复)
                  └──────────┘
```

**状态字段**:`status` enum `['active', 'suspended', 'banned']`

**状态切换规则**:

| from | to | 条件 |
|---|---|---|
| active | suspended | moderator/admin |
| suspended | active | moderator/admin |
| active / suspended | banned | admin |
| banned → active | admin 手动恢复 |

注:`deleted_at` 与 `status` 正交。软删等同账号注销(不可登录);banned 同样不可登录,但账号未注销可被复活。

## 不变量

- **I1**:`username` 全局唯一(**含软删,永久冻结**)
- **I2**:`email` 全局唯一(**含软删,永久冻结**)
- **I3**:`status IN ('suspended','banned')` 或 `deleted_at IS NOT NULL` 时,不可登录、不可发布 Thread/Post/创建 Tag(应用层)
- **I4**:`role='admin'` 且 `deleted_at IS NULL` 的用户数量 ≥ 1(系统级,应用层保证;**注:被 banned 的 admin 仍计数,因 status 可由其他 admin 取消**)
- **I5**:`deleted_at IS NOT NULL` 时其他字段不可改(审计字段除外)
- **I6**:`role` 升降仅 admin 可操作;**最后一个未软删的 admin 不可被降级、不可被软删**;**但允许被 ban**(运营对 admin 失控时仍可救火,banned admin 不参与 I4 中"可恢复"语义不变)

## 生命周期事件

- **on_create** → `user.registered`(payload: user_id)
- **on_update** → `user.updated`(payload: user_id, changed_fields)
- **on_status_change** → `user.status_changed`(payload: user_id, from, to, by)
- **on_role_change** → `user.role_changed`(payload: user_id, from, to, by)
- **on_login** → `user.logged_in`(payload: user_id;更新 last_login_at)
- **on_delete** → `user.deleted`(payload: user_id, by)

## 业务规则(领域级)

- **BR1**:User 软删后,其内容(Board/Thread/Post/Tag)不级联软删;在公开列表 API 中,作者名展示为"[已注销]",`created_by` 仍指向原 user_id 用于审计
- **BR2**:**`username` / `email` 永久冻结**,软删后不释放,新用户不可注册同名(D3 决策)— 配合 I1/I2 的全局 UNIQUE 实现
- **BR3**:邮箱验证机制(`email_verified_at`)与密码重置流程留至 v1.1,本期不建模
- **BR4**:`role` 默认 `'user'`;moderator/admin 由现任 admin 在后台升级
- **BR5**:admin 允许被 ban(I6),banned admin 仍占 role;但系统应至少保留 1 个 `status='active'` 的 admin 以保运营可达——此条由运营流程兜底,不在数据库层强制

## 索引建议

- `UNIQUE(username)` — 全局,含软删(永久冻结)
- `UNIQUE(email)` — 全局,含软删(永久冻结)
- `(role, status)` — 后台运营列表
- `(last_login_at DESC) WHERE deleted_at IS NULL` — 活跃用户榜

## 待确认

(全部已定型)

- ~~`email_verified_at`~~ → v1 不做,留 v1.1(BR3)
- ~~username/email 软删后是否释放~~ → **永久冻结**,不释放(D3,I1/I2/BR2)
- ~~admin ban/降级保护边界~~ → 最后一个 active admin 不可降级/软删,**可被 ban**(I6,BR5)
- ~~`locale` / `timezone` 字段~~ → v1 不做

## 参考

- 关联 API:(待 api-design 阶段产出后填)
- 关联前端页面:(待 mock-align 阶段产出后填)
