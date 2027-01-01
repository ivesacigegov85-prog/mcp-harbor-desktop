import { test, expect } from '@playwright/test'

test('theme text contrast and less polling on an idle 760 px window', async ({ page }) => {
  const calls: string[] = []
  page.on('request', (r) => {
    if (r.url().endsWith('/__testRPC')) calls.push(r.postDataJSON().action)
  })
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.setViewportSize({ width: 760, height: 570 })
  await page.clock.install()
  await page.goto('/')
  await expect(page.locator('main h1')).toBeVisible()
  await expect(page.locator('.server-row .running')).toHaveCount(0)
  const requests = () => calls.filter((x) => x === 'view').length
  const initial = requests()
  await page.clock.fastForward(8000)
  expect(requests()).toEqual(initial)
  await page.clock.fastForward(6400)
  await expect.poll(requests).toBe(initial + 1)
  const toggle = page.getByRole('button', { name: '切换主题', exact: true })
  for (const theme of ['light', 'dark']) {
    await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
    const contrast = await page.evaluate(() => {
      const css = getComputedStyle(document.documentElement)
      const colors = document.createElement('canvas').getContext('2d')!
      const luminance = (token: string) => {
        const value = css.getPropertyValue('--' + token).trim()
        if (!CSS.supports('color', value)) throw Error(token)
        // Resolve shorthands such as #fff before reading the sRGB channels.
        colors.fillStyle = value
        const v = colors.fillStyle
        if (!/^#[\da-f]{6}$/i.test(v)) throw Error(token)
        const [r, g, b] = [1, 3, 5].map((i) => {
          const x = parseInt(v.slice(i, i + 2), 16) / 255
          return x <= 0.04045 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4
        })
        return 0.2126 * r + 0.7152 * g + 0.0722 * b
      }
      return [
        ['ink', 'paper'],
        ['ink', 'bg'],
        ['muted', 'bg'],
        ['muted', 'paper'],
        ['muted', 'subtle'],
        ['faint', 'paper'],
        ['faint', 'rail'],
        ['faint', 'wash'],
        ['blue', 'wash'],
        ['blue', 'paper'],
        ['good', 'mint'],
        ['warn', 'peach'],
        ['bad', 'rose'],
        ['purple', 'lilac'],
      ].map(([text, bg]) => {
        const x = luminance(text),
          y = luminance(bg)
        return { text, bg, ratio: (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05) }
      })
    })
    for (const { text, bg, ratio } of contrast)
      expect(ratio, theme + ' ' + text + ' / ' + bg).toBeGreaterThanOrEqual(4.5)
    console.log(
      theme,
      contrast.length,
      'text pairs · minimum',
      Math.min(...contrast.map((x) => x.ratio)).toFixed(2),
    )
    await toggle.click()
  }
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light')
  expect(calls.filter((x) => ['call', 'search', 'start', 'install'].includes(x))).toEqual([])
})
