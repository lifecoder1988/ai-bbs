# 批量 API 设计的跨接口一致性检查

输出总览前必须过完。

## A. 与 CLAUDE.md 全局约定对齐

- [ ] operation_id 风格符合 `<verb><Resource>` (`createTask` 不是 `task_create`)
- [ ] 错误码 UPPER_SNAKE_CASE
- [ ] 资源路径复数 (`/tasks`)
- [ ] 错误响应都用 ErrorEnvelope
- [ ] 鉴权 401 + ownership 在 schema 明写
- [ ] 审计字段标准化(actor/target/action/trace_id)

## B. OpenAPI 与业务契约一致

- [ ] openapi.yaml 中每个 endpoint 都有对应的 docs/api-contracts/<operation_id>.yaml
- [ ] 反之亦然(没有"孤儿"契约文件)
- [ ] schema 字段名、类型、必填性两边一致
- [ ] 错误码两边一致

## C. 命名一致

- [ ] 同概念字段跨接口同名同型(user_id 不混 userId/owner_id/creator_id)
- [ ] 资源命名风格统一(snake_case for body, camelCase 在 query 不混)

## D. 错误码

- [ ] 同类错误同一 code(不要 USER_NOT_EXISTS 和 USER_NOT_FOUND 混用)
- [ ] 业务规则违反类错误能让前端区分到具体规则,不是泛泛的 `VALIDATION_FAILED`
- [ ] 每个 errors 条目能在 OpenAPI 中找到对应 4xx response

## E. 分页 / 排序 / 过滤

- [ ] 所有列表接口分页风格统一(都 cursor 或都 offset)
- [ ] 分页参数名一致
- [ ] limit 上限一致(全局看 CLAUDE.md 或 _conventions)
- [ ] 排序参数风格统一

## F. 时间与 ID

- [ ] 时间字段类型一致(都 ISO 8601 字符串)
- [ ] ID 类型一致(都 uuid)
- [ ] 通用字段 created_at / updated_at / deleted_at 暴露策略一致

## G. 副作用

- [ ] 所有写操作都标了事件发布(对应领域模型的生命周期事件)
- [ ] 所有写操作都写审计
- [ ] 缓存失效策略一致

## H. 幂等性

- [ ] PUT / DELETE 都 `is_idempotent: true`
- [ ] POST 创建类是否考虑了 Idempotency-Key?
- [ ] 同模块写操作并发策略一致

## I. 与领域模型一致

- [ ] 每个 API 涉及的实体都在 docs/domain/ 有 confirmed 文档
- [ ] API 中字段都能在领域模型的字段表找到(没有凭空字段)
- [ ] 状态切换符合领域的状态机定义
- [ ] 业务规则与领域 BR 不冲突(应用层 R 可以更严,但不能放宽)

## J. 完整性

- [ ] 每个业务契约 yaml `status: draft`
- [ ] 每个业务契约都覆盖 5 类 test_cases
- [ ] 跨接口共用约定抽到 OpenAPI components / 或 CLAUDE.md
- [ ] 接口清单和当初对齐的一致

---

## 通过标准

每项 ✅,声明"已通过批量一致性自检"。
