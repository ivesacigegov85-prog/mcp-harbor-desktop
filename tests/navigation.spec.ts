import { test, expect } from '@playwright/test'
import { mkdirSync } from 'node:fs'

test('keyboard search, local commands and guarded instructions in two languages', async ({ page }) => {
  const btn = (name: string) => page.getByRole('button', { name, exact: true })
  const failures: string[] = []
  page.on('pageerror', (e) => failures.push(e.message))
  const actions: string[] = []
  page.on('request', (r) => {
    if (r.url().endsWith('/__testRPC')) actions.push(r.postDataJSON().action)
  })
  await page.setViewportSize({ width: 760, height: 570 })
  await page.goto('/')
  await expect(page.locator('main h1')).toBeVisible()
  const finder = page.locator('.finder')
  const input = finder.getByRole('combobox')
  const assistant = page.locator('.modal.assistant')
  for (const en of [false, true]) {
    const toggle = en ? 'Toggle theme' : '切换主题'
    if (en) await btn('Switch to English').click()
    await expect(btn(toggle)).toBeVisible()
    await page.keyboard.press('Control+k')
    await expect(input).toBeFocused()
    await expect(input).toHaveAttribute('aria-activedescendant', 'quick-0')
    await input.press('ArrowDown')
    await expect(input).toHaveAttribute('aria-activedescendant', 'quick-1')
    await input.press('ArrowUp')
    await input.press('ArrowUp')
    await expect(finder.getByRole('option', { selected: true })).toBeInViewport()
    await input.fill(en ? 'Harbor stopped' : 'Harbor 已停止')
    await expect(finder.getByRole('option', { selected: true })).toContainText('Harbor Toolbox')
    await input.fill(en ? 'offline catalog' : '离线目录')
    await input.press('Enter')
    await expect(btn(en ? 'Offline catalog' : '离线目录')).toHaveAttribute('aria-pressed', 'true')
    await expect(page.locator('.offline-shelf, .card .empty').first()).toBeVisible()
    await btn(toggle).click()
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
    await page.keyboard.press('Control+k')
    await expect(input).toBeFocused()
    await input.fill(en ? 'start then stop Harbor Toolbox' : '先启动再停止 Harbor Toolbox')
    await input.press('Enter')
    await expect(assistant.locator('form input')).toBeFocused()
    await expect(assistant.locator('.ask-turn')).toHaveCount(0)
    await assistant.locator('form input').press('Enter')
    await expect(assistant.locator('.ask-turn')).toContainText(en ? 'multiple steps' : '多个步骤')
    await expect(assistant.locator('.ask-plan')).toHaveCount(0)
    await page.keyboard.press('Escape')
    await page.keyboard.press('Control+k')
    await expect(input).toHaveValue('')
    for (const node of [finder, page.locator('main')])
      expect(await node.evaluate((e) => e.scrollWidth - e.clientWidth)).toBeLessThanOrEqual(1)
    if (process.env.HARBOR_CAPTURE && en) {
      mkdirSync('build/screens', { recursive: true })
      await page.screenshot({ path: 'build/screens/quick-find-dark.png', animations: 'disabled' })
    }
    await page.keyboard.press('Escape')
    await btn(toggle).click()
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'light')
  }
  await btn('切换到中文').click()
  await expect(btn('Switch to English')).toBeVisible()
  expect(failures).toEqual([])
  expect(
    actions.filter((a) =>
      ['search', 'start', 'stop', 'doctor', 'install', 'call', 'repository', 'metadata'].includes(a),
    ),
  ).toEqual([])
})

test('actual registry pages, offline filtering, cache removal and browse restoration', async ({
  page,
}) => {
  test.skip(process.env.HARBOR_LIVE !== '1', 'Public registry metadata only')
  const btn = (name: string) => page.getByRole('button', { name, exact: true })
  const queries: string[] = []
  page.on('request', (r) => {
    if (!r.url().endsWith('/__testRPC')) return
    const { action } = r.postDataJSON()
    if (['search', 'repository', 'metadata', 'install'].includes(action)) queries.push(action)
  })
  await page.goto('/')
  await btn('Switch to English').click()
  await btn('Discover').click()
  await page.locator('.search-form input').fill('filesystem')
  await btn('Search').click()
  await expect(page.locator('.listing').nth(1)).toBeVisible({ timeout: 30000 })
  await page.locator('.compare-add').first().click()
  await page.getByLabel('Sort by').selectOption('name')
  await btn('Overview').click()
  await btn('Discover').click()
  await expect(page.locator('.search-form input')).toHaveValue('filesystem')
  await expect(page.locator('.compare-add[aria-pressed="true"]')).toHaveCount(1)
  await expect(page.getByLabel('Sort by')).toHaveValue('name')
  await page.reload()
  await btn('Discover').click()
  await btn('Offline catalog').click()
  await expect(page.locator('.local-listing').first()).toBeVisible()
  const search = page.locator('.offline-tools input')
  await search.fill('filesystem')
  await expect(page.locator('.local-listing').first()).toBeVisible()
  if (process.env.HARBOR_CAPTURE) {
    mkdirSync('build/screens', { recursive: true })
    await page.evaluate(() => document.fonts.ready)
    await page.screenshot({ path: 'build/screens/offline-catalog.png', animations: 'disabled' })
  }
  await search.fill('no-match-for-this-local-query-12940')
  await expect(page.getByText('No offline matches')).toBeVisible()
  await btn('Clear filters').click()
  await page.setViewportSize({ width: 760, height: 570 })
  await btn('Toggle theme').click()
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
  expect(await page.locator('main').evaluate((n) => n.scrollWidth - n.clientWidth)).toBeLessThanOrEqual(
    1,
  )
  await btn('Clear cache').click()
  await btn('Cancel').click()
  await expect(page.locator('.local-listing').first()).toBeVisible()
  await btn('Clear cache').click()
  await page.getByRole('dialog').getByRole('button', { name: 'Clear cache' }).click()
  await expect(page.getByText('No cached listings yet')).toBeVisible()
  await btn('Toggle theme').click()
  await btn('切换到中文').click()
  await expect(btn('Switch to English')).toBeVisible()
  expect(queries).toEqual(['search'])
})
