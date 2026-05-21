/**
 * @journey J<N> <一句话描述>
 * @covers <operation_id 列表>
 */
import { test, expect } from '@playwright/test'

// 每个旅程独立,用唯一前缀避免数据冲突
const RUN_ID = Date.now().toString(36)

test.describe('J<N>: <旅程名>', () => {
  test.beforeAll(async () => {
    // 准备:重置 DB / 创建测试用户 / seed 数据
  })

  test.afterAll(async () => {
    // 清理:删除测试数据
  })

  test('<具体场景>', async ({ page }) => {
    // 1. 准备状态
    await page.goto('/')

    // 2. 用户操作
    await page.getByRole('button', { name: '...' }).click()

    // 3. 关键断言
    await expect(page.getByText('...')).toBeVisible()

    // 4. 验证副作用(可选)
    // 例如:DB 中数据已写入
    // const res = await fetch('http://localhost:8000/api/v1/...')
    // expect(res.status).toBe(200)
  })

  test('<异常路径场景>', async ({ page }) => {
    // 测试错误处理:
    // - 网络错误
    // - 鉴权过期
    // - 业务规则违反(展示友好错误)
  })
})
