# Mock 对齐:CLI 命令速查

## 一次性安装(项目首次接入时)

```bash
cd frontend
npm install -D openapi-typescript orval msw
npx msw init public/ --save
```

## 每次 OpenAPI 变更后

```bash
# 重新生成类型(必跑)
cd frontend
npx openapi-typescript ../openapi/openapi.yaml -o src/api/types.ts

# 重新生成 client(如使用 orval)
npx orval --input ../openapi/openapi.yaml \
          --output src/api/client.ts \
          --client react-query

# 类型检查(必跑)
npx tsc --noEmit
```

## 启动 MSW

入口文件(`src/main.tsx`):

```ts
async function enableMocking() {
  if (import.meta.env.MODE !== 'mock') return
  const { worker } = await import('./mocks/browser')
  await worker.start({ onUnhandledRequest: 'warn' })
}

enableMocking().then(() => {
  ReactDOM.createRoot(document.getElementById('root')!).render(<App />)
})
```

运行:

```bash
# mock 模式
VITE_MODE=mock npm run dev

# 真接口模式(阶段 5 frontend-wire 之后)
npm run dev
```

## 验证 MSW 工作

1. 打开 dev server,F12 → Network
2. 应看到请求 URL 是真实的(如 `/api/v1/tasks`)但被 Service Worker 拦截
3. 在 Application → Service Workers 能看到 `mockServiceWorker.js` 已注册

## 测试时用 MSW

`src/mocks/server.ts`:

```ts
import { setupServer } from 'msw/node'
import { taskHandlers } from './handlers/tasks'
import { userHandlers } from './handlers/users'

export const server = setupServer(...taskHandlers, ...userHandlers)
```

测试 setup:

```ts
beforeAll(() => server.listen())
afterEach(() => server.resetHandlers())
afterAll(() => server.close())
```
