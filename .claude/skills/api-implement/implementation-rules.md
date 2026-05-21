# 实现规范(api-implement)

## 分层硬规则

| 层 | 允许做 | 禁止做 | 测试范围 |
|---|---|---|---|
| Handler | 解析输入 / 调 service / 包装响应 / catch BusinessError → ErrorEnvelope | 业务判断、SQL、调外部服务 | 路由 + 序列化 |
| Service | 业务规则(R)、编排、副作用、抛 BusinessError | SQL、HTTP 概念(req/res)| 单元测试主战场 |
| Repository | CRUD,默认过滤 deleted_at | 业务规则、调其他 service | 集成测试(用真 DB)|

跨层单向:Handler → Service → Repository,不可逆。

## R 规则代码注释规范

```python
# backend/src/services/tasks.py

def create_task(actor: User, project_id: UUID, payload: CreateTaskInput, ctx: RequestContext) -> Task:
    # R1: title trim 后非空
    title = payload.title.strip()
    if not title:
        raise BusinessError(code='INVALID_INPUT', status=400, message='title required')

    # R2: due_date 不可早于今天
    if payload.due_date and payload.due_date < date.today():
        raise BusinessError(code='INVALID_DUE_DATE', status=422)

    project = project_repo.get(project_id)
    if not project:
        raise BusinessError(code='PROJECT_NOT_FOUND', status=404)
    if project.owner_id != actor.id:
        raise BusinessError(code='FORBIDDEN', status=403)

    # R3: assignee 必须是有效 User
    if payload.assignee_id:
        if not user_repo.exists_active(payload.assignee_id):
            raise BusinessError(code='INVALID_ASSIGNEE', status=422)

    # R5: Project 内未完结任务数上限 1000
    open_count = task_repo.count_open_in_project(project_id)
    if open_count >= 1000:
        raise BusinessError(code='PROJECT_TASK_LIMIT', status=422)

    # R4: status 强制 todo(忽略 payload 里可能传的 status)
    task = task_repo.create(
        project_id=project_id,
        title=title,
        description=payload.description,
        status='todo',
        priority=payload.priority or 'medium',
        due_date=payload.due_date,
        assignee_id=payload.assignee_id,
        created_by=actor.id,
    )

    # --- Side effects ---
    # 副作用 1:审计日志
    audit.log(
        actor_id=actor.id,
        target_id=task.id,
        action='task.create',
        changed_fields=['title','description','priority','due_date','assignee_id'],
        ctx=ctx,
    )
    # 副作用 2:发布事件 task.created
    event_bus.publish('task.created', {
        'task_id': str(task.id),
        'project_id': str(project_id),
        'created_by': str(actor.id),
    })
    # 副作用 3:若有 assignee,发布 task.assigned
    if task.assignee_id:
        event_bus.publish('task.assigned', {
            'task_id': str(task.id),
            'assignee_id': str(task.assignee_id),
            'by': str(actor.id),
        })
    # 副作用 4:失效缓存
    cache.delete(f'project_tasks:{project_id}')

    # 可观测
    logger.info('task_created', extra={
        'actor_id': str(actor.id),
        'project_id': str(project_id),
        'task_id': str(task.id),
        'trace_id': ctx.trace_id,
        'request_id': ctx.request_id,
    })
    metrics.increment('tasks_create_total', tags={'result': 'success'})

    return task
```

**Review 时**:在 service 文件里 `grep '# R'`,条数必须等于业务契约 R 的条数。

## 错误抛出规范

所有业务错误用统一异常 `BusinessError`:

```python
# backend/src/core/errors.py
class BusinessError(Exception):
    def __init__(self, code: str, status: int = 422, message: str = '', details: dict = None):
        self.code = code
        self.status = status
        self.message = message or code
        self.details = details or {}
```

Handler 层统一捕获:

```python
@app.exception_handler(BusinessError)
async def business_error_handler(request, exc: BusinessError):
    return JSONResponse(
        status_code=exc.status,
        content={
            'error': {
                'code': exc.code,
                'message': exc.message,
                'details': exc.details,
                'trace_id': request.state.trace_id,
            }
        }
    )
```

## 测试规范

每个 test_case 一个独立函数:

```python
# backend/tests/unit/test_create_task.py

def test_happy_owner_creates_minimal_task(owner_client, project):
    resp = owner_client.post(f'/api/v1/projects/{project.id}/tasks', json={'title': '新任务'})
    assert resp.status_code == 201
    data = resp.json()
    assert data['title'] == '新任务'
    assert data['status'] == 'todo'
    assert data['priority'] == 'medium'
    # 副作用断言
    assert audit_log_was_written(action='task.create', target_id=data['id'])
    assert event_was_published('task.created', task_id=data['id'])


def test_validation_empty_title(owner_client, project):
    resp = owner_client.post(f'/api/v1/projects/{project.id}/tasks', json={'title': '   '})
    assert resp.status_code == 400
    assert resp.json()['error']['code'] == 'INVALID_INPUT'


def test_validation_title_too_long(owner_client, project):
    resp = owner_client.post(f'/api/v1/projects/{project.id}/tasks', json={'title': 'x' * 201})
    assert resp.status_code == 400


def test_auth_no_token(anonymous_client, project):
    resp = anonymous_client.post(f'/api/v1/projects/{project.id}/tasks', json={'title': 't'})
    assert resp.status_code == 401


def test_auth_not_owner(other_user_client, project):
    resp = other_user_client.post(f'/api/v1/projects/{project.id}/tasks', json={'title': 't'})
    assert resp.status_code == 403


def test_business_due_date_in_past(owner_client, project):
    yesterday = (date.today() - timedelta(days=1)).isoformat()
    resp = owner_client.post(f'/api/v1/projects/{project.id}/tasks',
                              json={'title': 't', 'due_date': yesterday})
    assert resp.status_code == 422
    assert resp.json()['error']['code'] == 'INVALID_DUE_DATE'


def test_business_task_limit(owner_client, project, db):
    # 预填 1000 个未完结任务
    seed_tasks(db, project.id, count=1000)
    resp = owner_client.post(f'/api/v1/projects/{project.id}/tasks', json={'title': 't'})
    assert resp.status_code == 422
    assert resp.json()['error']['code'] == 'PROJECT_TASK_LIMIT'


def test_edge_idempotency_key_replay(owner_client, project):
    headers = {'Idempotency-Key': 'abc-123'}
    r1 = owner_client.post(f'/api/v1/projects/{project.id}/tasks',
                            json={'title': 't'}, headers=headers)
    r2 = owner_client.post(f'/api/v1/projects/{project.id}/tasks',
                            json={'title': 't'}, headers=headers)
    assert r1.json()['id'] == r2.json()['id']
    # 副作用只发生一次
    assert count_audit_logs(action='task.create') == 1


def test_edge_project_not_found(owner_client):
    resp = owner_client.post('/api/v1/projects/00000000-0000-0000-0000-000000000000/tasks',
                              json={'title': 't'})
    assert resp.status_code == 404
    assert resp.json()['error']['code'] == 'PROJECT_NOT_FOUND'


def test_edge_status_in_body_ignored(owner_client, project):
    """R4: 即使 body 含 status,也强制为 todo"""
    resp = owner_client.post(f'/api/v1/projects/{project.id}/tasks',
                              json={'title': 't', 'status': 'done'})
    # 实现选项: 422 拒绝(additionalProperties: false)或忽略
    # 按业务契约 R4 = 忽略,但 OpenAPI additionalProperties: false 应该拒绝
    # 这种矛盾应该在 schema 阶段就发现;实现时按 OpenAPI 严格走
    assert resp.status_code in (201, 400)
```

**不允许**:
- 多个 case 合并到一个函数
- 只测 happy path 跳过其他类
- 副作用不断言(必须 assert 审计 / 事件 / 缓存失效真的发生)

## Migration 规范

发现需要新增表/字段,**先停下报告**:

```
实现 createTask 需要新表 tasks。SQL 提案:

CREATE TABLE tasks (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id UUID NOT NULL REFERENCES projects(id),
  title TEXT NOT NULL CHECK (length(title) BETWEEN 1 AND 200),
  description TEXT,
  status TEXT NOT NULL DEFAULT 'todo' CHECK (status IN ('todo','in_progress','done','cancelled')),
  priority TEXT NOT NULL DEFAULT 'medium' CHECK (priority IN ('low','medium','high')),
  due_date DATE,
  assignee_id UUID REFERENCES users(id),
  completed_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_by UUID NOT NULL REFERENCES users(id),
  deleted_at TIMESTAMPTZ,
  -- I1 不变量:完成态 ⟺ completed_at 非空
  CHECK ((status = 'done') = (completed_at IS NOT NULL))
);
CREATE INDEX idx_tasks_project_status_created ON tasks (project_id, status, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_tasks_assignee_status ON tasks (assignee_id, status) WHERE deleted_at IS NULL;

文件:backend/migrations/0003_create_tasks.sql

同意继续吗?
```

得到同意后**新建** migration,不改已有的。

## 严禁清单

1. ❌ 修改 docs/api-contracts/*.yaml 的业务字段(只能改 status / implemented_at)
2. ❌ 修改 openapi/openapi.yaml
3. ❌ 修改 docs/domain/*
4. ❌ 修改 CLAUDE.md
5. ❌ 修改 do_not_touch 列出的文件
6. ❌ 修改 backend/migrations/ 已有文件(只能新增)
7. ❌ "顺手"重构无关代码
8. ❌ pip install / poetry add 新依赖不询问
9. ❌ 用 print 调试(必须 logger)
10. ❌ 在 handler 写业务判断
11. ❌ 在 service 引入 HTTP 概念
12. ❌ 跳过 test_case
13. ❌ 副作用不在测试中断言

## 发现 schema 问题

1. 立即停止当前接口的实现
2. 报告问题 + 提议方案
3. 等用户决定
4. 把对应 yaml status 改回 draft,提示走 api-design
5. 修订 confirmed 后继续

已经实现了一部分的接口:**不要回滚**,但在批量总结里明确标注"X 实现中断,等 schema 修订"。
