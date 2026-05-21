// @status placeholder      <- 改 mock 时改为 aligned
// @covers <operation_id, ...>
// @aligned_at <YYYY-MM-DD>
// @based_on openapi/openapi.yaml

import { http, HttpResponse } from 'msw'
import type { components } from '../../api/types'

// 用 OpenAPI 生成的类型,字段错会编译报错
type Resource = components['schemas']['Resource']

// 模拟数据存储(简单内存即可,无需真实持久化)
const store: Resource[] = [
  // ... 填几条样本数据
]

export const resourceHandlers = [
  // GET /api/v1/<resource>
  http.get('/api/v1/<resource>', () => {
    return HttpResponse.json({
      items: store,
      pagination: { next_cursor: null, has_more: false },
    })
  }),

  // GET /api/v1/<resource>/:id
  http.get('/api/v1/<resource>/:id', ({ params }) => {
    const found = store.find(r => r.id === params.id)
    if (!found) {
      return HttpResponse.json(
        { error: { code: 'RESOURCE_NOT_FOUND', message: 'Not found' } },
        { status: 404 }
      )
    }
    return HttpResponse.json(found)
  }),

  // POST /api/v1/<resource>
  http.post('/api/v1/<resource>', async ({ request }) => {
    const body = await request.json()
    // 简单校验
    if (!body || typeof body !== 'object') {
      return HttpResponse.json(
        { error: { code: 'INVALID_INPUT', message: 'Bad body' } },
        { status: 400 }
      )
    }
    const created: Resource = {
      id: crypto.randomUUID(),
      created_at: new Date().toISOString(),
      ...body as object,
    } as Resource
    store.push(created)
    return HttpResponse.json(created, { status: 201 })
  }),

  // ... PATCH / DELETE 类似
]
