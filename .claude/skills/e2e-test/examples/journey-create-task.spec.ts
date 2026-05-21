/**
 * @journey J1 新用户注册 → 创建项目 → 添加第一个任务
 * @covers registerUser, loginUser, createProject, listProjects, createTask, listTasks
 */
import { test, expect } from '@playwright/test'

const RUN_ID = Date.now().toString(36)
const EMAIL = `test_${RUN_ID}@example.com`
const PASSWORD = 'Test1234!'

test.describe('J1: new user first-time use', () => {
  test('full happy path', async ({ page }) => {
    // === Step 1:注册 ===
    await page.goto('/register')
    await page.fill('[data-testid=email]', EMAIL)
    await page.fill('[data-testid=password]', PASSWORD)
    await page.fill('[data-testid=name]', `测试用户 ${RUN_ID}`)
    await page.getByRole('button', { name: '注册' }).click()

    // 注册成功跳到登录页或直接进首页
    await expect(page).toHaveURL(/\/(login|projects)/)

    // === Step 2:登录(如果注册不自动登录)===
    if (page.url().endsWith('/login')) {
      await page.fill('[data-testid=email]', EMAIL)
      await page.fill('[data-testid=password]', PASSWORD)
      await page.getByRole('button', { name: '登录' }).click()
    }
    await expect(page).toHaveURL(/\/projects/)

    // === Step 3:列表为空,展示空状态 ===
    await expect(page.getByText(/还没有项目|create your first/i)).toBeVisible()

    // === Step 4:创建第一个项目 ===
    await page.getByRole('button', { name: /新建项目|new project/i }).click()
    await page.fill('[data-testid=project-name]', `我的第一个项目 ${RUN_ID}`)
    await page.getByRole('button', { name: /创建|create/i }).click()

    // 跳转到项目看板
    await expect(page).toHaveURL(/\/projects\/[a-f0-9-]+\/board/)
    await expect(page.getByText(`我的第一个项目 ${RUN_ID}`)).toBeVisible()

    // === Step 5:添加任务 ===
    await page.getByRole('button', { name: /添加任务|add task/i }).click()
    await page.fill('[data-testid=task-title]', `我的第一个任务 ${RUN_ID}`)
    await page.selectOption('[data-testid=task-priority]', 'high')
    await page.getByRole('button', { name: /保存|save/i }).click()

    // === 关键断言 ===
    // 任务出现在 todo 列
    const todoColumn = page.locator('[data-testid=column-todo]')
    await expect(todoColumn.getByText(`我的第一个任务 ${RUN_ID}`)).toBeVisible()

    // === Step 6:验证副作用(刷新页面后任务仍在)===
    await page.reload()
    await expect(todoColumn.getByText(`我的第一个任务 ${RUN_ID}`)).toBeVisible()
  })

  test('shows error when registering with existing email', async ({ page }) => {
    await page.goto('/register')
    await page.fill('[data-testid=email]', EMAIL)  // 同一邮箱
    await page.fill('[data-testid=password]', PASSWORD)
    await page.fill('[data-testid=name]', '另一个用户')
    await page.getByRole('button', { name: '注册' }).click()

    // 期望友好错误提示,带后端的 EMAIL_TAKEN code 的文案
    await expect(page.getByText(/邮箱已被使用|email already/i)).toBeVisible()
    // 不应跳转
    await expect(page).toHaveURL(/\/register/)
  })

  test('shows validation error for invalid email', async ({ page }) => {
    await page.goto('/register')
    await page.fill('[data-testid=email]', 'not-an-email')
    await page.fill('[data-testid=password]', PASSWORD)
    await page.fill('[data-testid=name]', 'X')
    await page.getByRole('button', { name: '注册' }).click()

    await expect(page.getByText(/邮箱格式|invalid email/i)).toBeVisible()
  })
})
