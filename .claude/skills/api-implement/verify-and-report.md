# Verify 与批量实现总结

## Verify 命令

主命令:`make backend-verify`,包含:

- `ruff check backend/`
- `mypy backend/`
- `pytest backend/tests/unit -v`
- `pytest backend/tests/contract -v`(schemathesis 跑 openapi)

任何一项失败必须修复后再跑,直到全绿。

如果项目没建 Makefile,手动跑等价命令。

## 总结输出格式(强制)

```markdown
# 批量实现总结

## 范围
本次实现 N 个 API。

| operation_id | status | 备注 |
|---|---|---|
| registerUser | ✅ implemented | |
| loginUser | ✅ implemented | |
| createTask | ⚠️ 中断 | 见下方 schema 问题 |
| ... | | |

## 改动文件

| 文件 | 变更 | 行数 |
|---|---|---|
| backend/migrations/0003_create_tasks.sql | 新增 | +35 |
| backend/src/repositories/tasks.py | 新增 | +120 |
| backend/src/services/tasks.py | 新增 | +260 |
| backend/src/handlers/tasks.py | 新增 | +95 |
| backend/src/schemas/tasks.py | 新增 | +45 |
| backend/tests/unit/test_create_task.py | 新增 | +280(11 个测试) |
| ... | | |

## Business Rules 实现位置

### createTask
- R1(title 非空)→ services/tasks.py:34
- R2(due_date)→ services/tasks.py:39
- R3(assignee 有效)→ services/tasks.py:52
- R4(强制 status=todo)→ services/tasks.py:64
- R5(任务上限)→ services/tasks.py:58

### updateTask
- ...

## Side Effects 落地

### createTask
- ✅ 审计日志 → services/tasks.py:78
- ✅ task.created 事件 → services/tasks.py:83
- ✅ task.assigned 事件(条件)→ services/tasks.py:89
- ✅ 缓存失效 → services/tasks.py:95

## 测试覆盖

| operation_id | happy | val | auth | biz | edge | 总 | 通过 |
|---|---|---|---|---|---|---|---|
| registerUser | 1 | 5 | 0 | 3 | 2 | 11 | ✅ |
| loginUser | 2 | 3 | 0 | 4 | 2 | 11 | ✅ |
| createTask | 2 | 7 | 3 | 4 | 4 | 20 | ✅ |
| ... | | | | | | | |

## Verify 结果

```
$ make backend-verify
✅ ruff check (0 errors)
✅ mypy (0 errors)
✅ pytest unit (62 passed in 4.3s)
✅ pytest contract / schemathesis (840 cases passed in 12s)
```

## 偏离 Schema 的地方

**主动报告,哪怕只是小偏离。**

- 无 / 或:
- createTask: schema test_case `edge` 中"body 含 status=done"业务契约说"忽略",
  但 OpenAPI 的 schema 是 `additionalProperties: false` 会自动拒绝为 400 INVALID_INPUT。
  按 OpenAPI 走更严格,实际行为是 400。需要 schema 修订吗?

## 实现中发现的 Schema 问题

- 无 / 或:
- updateTask R3 提到"已 cancelled 不可修改",但没列在 errors 里。
  我加了 422 TASK_CANCELLED 抛错,但 schema 应补充这个错误码。

## 状态变更

```yaml
# 已自动更新
docs/api-contracts/registerUser.yaml: status=implemented, implemented_at=2026-05-21
docs/api-contracts/loginUser.yaml:    status=implemented, implemented_at=2026-05-21
docs/api-contracts/createTask.yaml:   status=confirmed  (实现中断,等修订)
```

## 下一步建议

- (如有中断)修订上述 schema 问题
- 启动 dev server 手动 smoke test:`make backend-dev`
- 调用 frontend-wire skill 切换前端到真接口
```

## 严禁

1. ❌ 跳过 verify 直接报告完成
2. ❌ "X 个测试没过但不影响主流程"
3. ❌ 偏离 schema 不主动报告
4. ❌ 总结只写"完成了"三个字
5. ❌ 不数,用"大约 N 个测试"
