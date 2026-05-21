// @status aligned
// @covers listTasks, getTask, createTask, updateTask, deleteTask
// @aligned_at 2026-05-21
// @based_on openapi/openapi.yaml

import { http, HttpResponse } from 'msw'
import type { components } from '../../api/types'

type Task = components['schemas']['Task']
type CreateTaskBody = components['schemas']['CreateTaskBody']

const tasks: Task[] = [
  {
    id: '11111111-1111-1111-1111-111111111111',
    project_id: 'p1111111-1111-1111-1111-111111111111',
    title: '设计领域模型',
    description: '完成 User / Project / Task 三个实体',
    status: 'done',
    priority: 'high',
    due_date: '2026-05-20',
    assignee_id: 'u1111111-1111-1111-1111-111111111111',
    completed_at: '2026-05-20T15:00:00Z',
    created_at: '2026-05-19T10:00:00Z',
    updated_at: '2026-05-20T15:00:00Z',
    created_by: 'u1111111-1111-1111-1111-111111111111',
    deleted_at: null,
  },
  {
    id: '22222222-2222-2222-2222-222222222222',
    project_id: 'p1111111-1111-1111-1111-111111111111',
    title: '产 OpenAPI 契约',
    description: null,
    status: 'in_progress',
    priority: 'high',
    due_date: '2026-05-22',
    assignee_id: 'u1111111-1111-1111-1111-111111111111',
    completed_at: null,
    created_at: '2026-05-20T16:00:00Z',
    updated_at: '2026-05-21T09:00:00Z',
    created_by: 'u1111111-1111-1111-1111-111111111111',
    deleted_at: null,
  },
]

export const taskHandlers = [
  // listTasks
  http.get('/api/v1/projects/:projectId/tasks', ({ params }) => {
    const filtered = tasks.filter(
      t => t.project_id === params.projectId && !t.deleted_at
    )
    return HttpResponse.json({
      items: filtered,
      pagination: { next_cursor: null, has_more: false },
    })
  }),

  // getTask
  http.get('/api/v1/tasks/:id', ({ params }) => {
    const task = tasks.find(t => t.id === params.id && !t.deleted_at)
    if (!task) {
      return HttpResponse.json(
        { error: { code: 'TASK_NOT_FOUND', message: 'Task not found' } },
        { status: 404 }
      )
    }
    return HttpResponse.json(task)
  }),

  // createTask
  http.post('/api/v1/projects/:projectId/tasks', async ({ params, request }) => {
    const body = (await request.json()) as Partial<CreateTaskBody>

    // 极简校验(对应业务契约的 R1)
    if (!body.title || body.title.trim() === '') {
      return HttpResponse.json(
        { error: { code: 'INVALID_INPUT', message: 'title required' } },
        { status: 400 }
      )
    }

    const now = new Date().toISOString()
    const task: Task = {
      id: crypto.randomUUID(),
      project_id: params.projectId as string,
      title: body.title,
      description: body.description ?? null,
      status: 'todo',           // R4: 强制 todo
      priority: body.priority ?? 'medium',
      due_date: body.due_date ?? null,
      assignee_id: body.assignee_id ?? null,
      completed_at: null,
      created_at: now,
      updated_at: now,
      created_by: 'u1111111-1111-1111-1111-111111111111', // mock 阶段固定
      deleted_at: null,
    }
    tasks.push(task)
    return HttpResponse.json(task, { status: 201 })
  }),

  // updateTask
  http.patch('/api/v1/tasks/:id', async ({ params, request }) => {
    const body = (await request.json()) as Partial<Task>
    const idx = tasks.findIndex(t => t.id === params.id && !t.deleted_at)
    if (idx < 0) {
      return HttpResponse.json(
        { error: { code: 'TASK_NOT_FOUND', message: 'Not found' } },
        { status: 404 }
      )
    }
    // I1 不变量:status=done 时设 completed_at,反之清空
    const merged: Task = { ...tasks[idx], ...body, updated_at: new Date().toISOString() }
    if (merged.status === 'done' && !merged.completed_at) {
      merged.completed_at = new Date().toISOString()
    } else if (merged.status !== 'done') {
      merged.completed_at = null
    }
    tasks[idx] = merged
    return HttpResponse.json(merged)
  }),

  // deleteTask (软删)
  http.delete('/api/v1/tasks/:id', ({ params }) => {
    const idx = tasks.findIndex(t => t.id === params.id && !t.deleted_at)
    if (idx < 0) {
      return HttpResponse.json(
        { error: { code: 'TASK_NOT_FOUND', message: 'Not found' } },
        { status: 404 }
      )
    }
    tasks[idx].deleted_at = new Date().toISOString()
    return new HttpResponse(null, { status: 204 })
  }),
]
