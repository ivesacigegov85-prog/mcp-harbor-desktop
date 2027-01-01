import { test, expect } from '@playwright/test'

test('rapid language and theme changes both survive reopening', async ({ page }) => {
  await page.goto('/')
  const root = page.locator('html')
  const controls = page
    .locator('header')
    .getByRole('button', { name: /^(Switch to English|切换到中文|Toggle theme|切换主题)$/ })
  await expect(controls).toHaveCount(2)
  const initialTheme = await root.getAttribute('data-theme')
  const initialLang = await root.getAttribute('lang')
  const changeBoth = async (theme: string, lang: string) => {
    // Two clicks before either preference write can return from the Go backend.
    await controls.evaluateAll((buttons) => {
      for (const button of buttons) (button as HTMLButtonElement).click()
    })
    await expect(root).toHaveAttribute('lang', lang)
    await expect(root).toHaveAttribute('data-theme', theme)
    await page.reload()
    await expect(controls).toHaveCount(2)
    await expect(root).toHaveAttribute('lang', lang)
    await expect(root).toHaveAttribute('data-theme', theme)
  }
  await changeBoth(initialTheme === 'dark' ? 'light' : 'dark', initialLang === 'en' ? 'zh-CN' : 'en')
  await changeBoth(initialTheme!, initialLang!)
})
