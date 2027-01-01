import { test, expect } from '@playwright/test'

test('official catalog to real dependency checks, cancel before installation', async ({ page }) => {
  test.skip(process.env.HARBOR_LIVE !== '1', 'Opt in to public registry metadata checks')
  const btn = (name: string) => page.getByRole('button', { name, exact: true })
  await page.goto('/')
  await expect(page.locator('main h1')).toBeVisible()
  const chinese = await btn('Switch to English').isVisible()
  if (chinese) await btn('Switch to English').click()
  await btn('Discover').click()
  const query = 'io.github.modelcontextprotocol/server-filesystem'
  await page.locator('.searchbox input').fill(query)
  await btn('Search').click()
  await page.locator('.listing').filter({ hasText: query }).first().click({ timeout: 30000 })
  await btn('Add to wishlist').last().click()
  await expect(
    page.getByRole('dialog').getByRole('button', { name: 'Remove from wishlist' }),
  ).toBeVisible()
  await page.keyboard.press('Escape')
  await page.reload()
  await btn('Discover').click()
  await page.getByRole('button', { name: /^Wishlist/ }).click()
  await expect(page.locator('.wishlist-row')).toContainText(query)
  await btn('View details').click()
  await expect(page.getByRole('dialog')).toContainText(query, { timeout: 30000 })
  await btn('Remove from wishlist').last().click()
  await expect(page.locator('.wishlist-row')).toHaveCount(0)
  await btn('Set up install').click()
  const dialog = page.getByRole('dialog').last()
  await dialog.locator('textarea').fill(process.cwd())
  await btn('Check requirements').click()
  await expect(dialog).toContainText('https://registry.npmjs.org/', { timeout: 45000 })
  await expect(dialog).toContainText('--ignore-scripts')
  await expect(dialog).toContainText('@modelcontextprotocol/server-filesystem@')
  await expect(btn('Confirm install')).toBeEnabled()
  await btn('Back').click()
  await btn('Cancel').click()
  await expect(dialog).toHaveCount(0)
  if (chinese) {
    await btn('切换到中文').click()
    await expect(btn('Switch to English')).toBeVisible()
  }
})
