import { test, expect } from '@playwright/test'
import { mkdirSync } from 'node:fs'
test('discovery, wishlist and navigation work offline in both themes', async ({ page }) => {
  const btn = (name: string) => page.getByRole('button', { name, exact: true })
  const errors: string[] = []
  page.on('pageerror', (e) => errors.push(e.message))
  await page.goto('/')
  await expect(page.locator('main h1')).toBeVisible()
  if (!(await btn('Switch to English').isVisible())) await btn('切换到中文').click()
  await page.keyboard.press('Control+2')
  await expect(page.locator('.explore-hero')).toBeVisible()
  await expect(page.locator('.pick')).toHaveCount(3)
  await expect(page.locator('.explore-hero h2')).toHaveCSS('color', 'rgb(255, 255, 255)')
  await expect(page.locator('.listing')).toHaveCount(0)
  mkdirSync('build/screens', { recursive: true })
  for (const [width, height] of [
    [1360, 922],
    [760, 570],
    [1024, 740],
  ]) {
    await page.setViewportSize({ width, height })
    for (const dark of [false, true]) {
      if (dark) await btn('切换主题').click()
      await expect(page.locator('html')).toHaveAttribute('data-theme', dark ? 'dark' : 'light')
      expect(
        await page.locator('main').evaluate((e) => e.scrollWidth - e.clientWidth),
      ).toBeLessThanOrEqual(1)
      await page.evaluate(() => document.fonts.ready)
      if (process.env.HARBOR_CAPTURE)
        await page.screenshot({
          path: 'build/screens/discover-' + width + (dark ? '-dark' : '') + '.png',
          animations: 'disabled',
        })
      await page.keyboard.press('Control+j')
      const dialog = page.getByRole('dialog', { name: '下载与更新' })
      await expect(dialog).toBeVisible()
      await expect(dialog.getByRole('button', { name: '检查更新' })).toBeDisabled()
      await expect(dialog.getByText('尚无托管软件包')).toBeVisible()
      await expect(dialog.locator('.transfer-note')).toBeInViewport({ ratio: 1 })
      expect(await dialog.evaluate((e) => e.scrollWidth - e.clientWidth)).toBeLessThanOrEqual(1)
      if (process.env.HARBOR_CAPTURE && width === 760 && dark)
        await page.screenshot({ path: 'build/screens/downloads-dark.png' })
      await page.keyboard.press('Escape')
      await expect(dialog).toHaveCount(0)
      if (dark) await btn('切换主题').click()
    }
  }
  await btn('心愿单').focus()
  await page.keyboard.press('Enter')
  await expect(page.getByText('还没收藏想安装的服务')).toBeVisible()
  await btn('浏览目录').click()
  await expect(page.locator('.search-form input')).toBeVisible()
  await btn('Switch to English').click()
  await expect(btn('Wishlist')).toBeVisible()
  await btn('Downloads and updates · ' + (process.platform === 'darwin' ? '⌘ J' : 'Ctrl J')).click()
  await expect(page.getByText('No managed packages yet')).toBeVisible()
  await page.keyboard.press('Escape')
  await btn('Wishlist').click()
  await expect(page.getByText('Your wishlist is empty')).toBeVisible()
  await btn('切换到中文').click()
  await expect(btn('Switch to English')).toBeVisible()
  await page.keyboard.press('Control+1')
  await expect(page.locator('main h1')).toHaveText('概览')
  expect(errors).toEqual([])
})
