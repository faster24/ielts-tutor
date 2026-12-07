import { expect, test, type Page } from '@playwright/test'

// [ui] full learner loop in a real browser. The fake mic plays e2e/fixtures/learner-hello.wav
// ("Hello! How are you today? I like to play football.").
async function speakOnce(page: Page) {
  const button = page.getByTestId('talk-button')
  await expect(button).toHaveAttribute('data-status', 'idle')
  await button.click()
  await expect(button).toHaveAttribute('data-status', 'recording')
  await page.waitForTimeout(6_000) // fixture speech ends ~4.5 s in
  await button.click()
  await expect(button).toHaveAttribute('data-status', 'idle', { timeout: 120_000 })
}

async function replyAudioDuration(page: Page): Promise<number> {
  return page.getByTestId('reply-audio').evaluate(
    (el) =>
      new Promise<number>((resolve) => {
        const a = el as HTMLAudioElement
        if (a.readyState >= 1) resolve(a.duration)
        else a.addEventListener('loadedmetadata', () => resolve(a.duration), { once: true })
      }),
  )
}

test('speak -> transcript -> Claude reply -> reply audio, twice (history kept)', async ({ page }) => {
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Speak' })).toBeVisible()

  await speakOnce(page)
  await expect(page.getByTestId('error')).toHaveCount(0)
  await expect(page.getByTestId('msg-learner')).toHaveCount(1)
  await expect(page.getByTestId('msg-learner').first()).toContainText(/how are you/i)
  await expect(page.getByTestId('msg-tutor')).toHaveCount(1)
  await expect(page.getByTestId('msg-tutor').first()).not.toBeEmpty()
  expect(await replyAudioDuration(page)).toBeGreaterThan(1)

  await speakOnce(page)
  await expect(page.getByTestId('error')).toHaveCount(0)
  await expect(page.getByTestId('msg-learner')).toHaveCount(2)
  await expect(page.getByTestId('msg-tutor')).toHaveCount(2)
  await expect(page.getByRole('button', { name: 'Replay tutor reply' })).toHaveCount(2)

  // Record the actual conversation in the report (e2e/results/latest.json).
  const lines = await page.locator('.msg').evaluateAll((els) =>
    els.map((e) => `${e.querySelector('.who')?.textContent}: ${e.querySelector('.text')?.textContent}`),
  )
  test.info().annotations.push({ type: 'conversation', description: lines.join('\n') })
})
