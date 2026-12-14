import { expect as baseExpect, test, type Page } from '@playwright/test'

// No model calls in these specs: fail fast instead of the suite's 120 s default.
const expect = baseExpect.configure({ timeout: 10_000 })

// reading-api: list, test without answers, figure image, submit -> graded + saved, rejections.
test('reading api: tests, no answer leak, submit grades and saves', async ({ request }) => {
  const list = await (await request.get('/api/reading/tests')).json()
  expect(list.filter((t: { module: string }) => t.module === 'academic')).toHaveLength(4)
  expect(list.filter((t: { module: string }) => t.module === 'general')).toHaveLength(1)
  const res = await request.get('/api/reading/tests/cam1-ac-1')
  expect(res.status()).toBe(200)
  const body = await res.text()
  expect(body).not.toContain('"answer"')
  expect(JSON.parse(body).parts).toHaveLength(3)
  const img = await request.get('/api/reading/img/cam1-ac-2-q20.png')
  expect(img.headers()['content-type']).toBe('image/png')
  expect((await request.get('/api/reading/tests/nope')).status()).toBe(404)

  const sub = await request.post('/api/reading/tests/cam1-ac-1/submit', {
    data: { answers: { '1': 'preserve', '9': 'f', '16': 'YES', '26': 'E', '27': 'A', '29': 'Timber and stone.' }, mode: 'exam', elapsedSec: 60, overtime: false },
  })
  expect(sub.status()).toBe(200)
  const a = await sub.json()
  expect(a.result.score).toBe(6)
  expect(a.result.total).toBe(40)
  const back = await (await request.get(`/api/reading/attempts/${a.id}`)).json()
  expect(back.result.score).toBe(6)
  expect((await request.post('/api/reading/tests/cam1-ac-1/submit', { data: { mode: 'cheat' } })).status()).toBe(422)
  expect((await request.post('/api/reading/tests/cam1-ac-1/submit', { data: { mode: 'exam', answers: { '99': 'x' } } })).status()).toBe(422)
})

async function openTest(page: Page, id: string, mode: 'exam' | 'practice') {
  await page.goto('/')
  await page.evaluate(() => localStorage.clear())
  await page.getByRole('button', { name: 'Reading' }).click()
  await page.getByTestId(`reading-test-${id}`).click()
  await page.getByTestId(`mode-${mode}`).check()
  await page.getByTestId('start').click()
  await expect(page.getByTestId('reading-exam')).toBeVisible()
}

/** Real mouse drag from one passage paragraph to another (x offsets from each paragraph's left edge). */
async function drag(page: Page, from: number, to: number, x1 = 5, x2 = 200) {
  const a = (await page.locator(`[data-para="${from}"]`).boundingBox())!
  const b = (await page.locator(`[data-para="${to}"]`).boundingBox())!
  await page.mouse.move(a.x + x1, a.y + 10)
  await page.mouse.down()
  await page.mouse.move(b.x + x2, b.y + 10, { steps: 5 })
  await page.mouse.up()
}

// reading-exam-ui + reading-annotations: answer, highlight, note, reload keeps it all, jump to unanswered.
test('reading ui: answers, highlight and note survive reload; next unanswered; timer toggle', async ({ page }) => {
  await openTest(page, 'cam1-ac-1', 'exam')
  await expect(page.getByTestId('timer')).toContainText(/(59|60):\d\d/)
  await page.getByTestId('toggle-time').click()
  await expect(page.getByTestId('timer')).not.toContainText(/\d\d:\d\d/)
  await page.getByTestId('toggle-time').click()

  await page.getByTestId('answer-1').fill('preserve')
  await page.getByTestId('answer-9').check() // first option of Q9 (A)
  await page.getByTestId('flag-2').click()

  await expect(page.getByTestId('highlight-hint')).toBeVisible()
  await drag(page, 1, 1, 5, 120)
  await expect(page.getByTestId('highlight-popover')).toBeVisible()
  // pressing anywhere outside the picker cancels it like its X button
  await page.getByTestId('group-1').click({ position: { x: 5, y: 5 } })
  await expect(page.getByTestId('highlight-popover')).toBeHidden()
  await expect(page.getByTestId('passage').locator('.hl')).toHaveCount(0)
  await drag(page, 1, 1, 5, 120)
  await expect(page.getByTestId('highlight-popover')).toBeVisible()
  await page.getByRole('button', { name: 'Add note' }).click()
  await page.getByTestId('note-text').fill('early fire = gift')
  await page.getByTestId('save-note').click()
  await expect(page.getByTestId('passage').locator('.hl')).toHaveCount(1)

  await page.reload()
  await page.getByRole('button', { name: 'Reading' }).click()
  await page.getByTestId('reading-test-cam1-ac-1').click()
  await page.getByTestId('resume').click()
  await expect(page.getByTestId('answer-1')).toHaveValue('preserve')
  await expect(page.getByTestId('passage').locator('.hl')).toHaveCount(1)
  await expect(page.getByTestId('nav-q-2')).toHaveAttribute('aria-label', /flagged/)

  await page.getByTestId('open-notes').click()
  await expect(page.getByTestId('note-item')).toContainText('early fire = gift')
  await page.keyboard.press('Escape')

  // a drag across two paragraphs, released over the questions pane, highlights both pieces
  await drag(page, 1, 2, 300, 900)
  await page.getByRole('button', { name: 'Highlight', exact: true }).click()
  await expect(page.getByTestId('passage').locator('.hl')).toHaveCount(3)

  await page.getByTestId('next-unanswered').click()
  await expect(page.getByTestId('answer-2')).toBeFocused()

  // reader settings apply to the exam view
  await page.getByTestId('open-settings').click()
  await page.getByTestId('theme-yb').check()
  await page.getByTestId('size-l').check()
  await page.keyboard.press('Escape')
  await expect(page.getByTestId('reading-exam')).toHaveAttribute('data-reader-theme', 'yb')
  await expect(page.getByTestId('reading-exam')).toHaveAttribute('data-reader-size', 'l')
})

// reading-review: submit, confirm dialog, band + accuracy, incorrect list, approach, past attempt listed.
test('reading review: submit shows band, accuracy and incorrect answers; listed as past attempt', async ({ page }) => {
  await openTest(page, 'cam1-gt-1', 'practice')
  await page.getByTestId('part-2').click()
  await page.getByTestId('answer-22').check() // TRUE: correct
  await page.getByTestId('submit').click()
  await expect(page.getByTestId('confirm-unanswered')).toHaveText('40')
  await page.getByTestId('confirm-yes').click()
  await expect(page.getByTestId('review-summary')).toBeVisible()
  await expect(page.getByTestId('review-score')).toContainText('1/41')
  await expect(page.getByTestId('review-band')).toHaveText(/\d\.\d/)
  await page.getByTestId('wrong-1').click()
  await expect(page.getByTestId('approach-1')).toBeVisible()
  await expect(page.getByTestId('approach-1')).not.toContainText('No stored explanation')
  await expect(page.getByTestId('passage').locator('.evidence').first()).toBeAttached()
  await page.getByTestId('review-tab-all').click()
  await page.getByTestId('part-2').click()
  await expect(page.getByTestId('mark-22')).toContainText('Correct')
  await page.getByTestId('leave').click()
  await expect(page.getByTestId('past-attempts')).toContainText('General Training Test 1')
})

// exam mode hands the sheet in when time is up (draft started 61 minutes ago).
test('reading exam: auto-submits when time runs out', async ({ page }) => {
  await page.goto('/')
  await page.evaluate(() => {
    const t = Date.now() - 61 * 60_000
    localStorage.setItem('reading:draft:cam1-ac-2', JSON.stringify({ v: 1, mode: 'exam', startedAt: t, elapsedMs: 0, runningSince: t, answers: { '1': 'B' }, flags: [], highlights: [], part: 0 }))
  })
  await page.getByRole('button', { name: 'Reading' }).click()
  await page.getByTestId('reading-test-cam1-ac-2').click()
  await page.getByTestId('resume').click()
  await expect(page.getByTestId('review-summary')).toBeVisible()
  await expect(page.getByTestId('review-score')).toContainText('1/41')
})

// A note started near the bottom of the screen keeps Save note on screen, above the question bar.
for (const [w, h] of [[1280, 720], [375, 740]] as const) {
  test(`reading note near the screen bottom stays reachable (${w}px)`, async ({ page }) => {
    await page.setViewportSize({ width: w, height: h })
    await openTest(page, 'cam1-ac-1', 'practice')
    const bar = (await page.locator('.q-bar').boundingBox())!
    // the passage line just above the question bar
    const at = await page.evaluate((y) => {
      for (const p of document.querySelectorAll<HTMLElement>('[data-testid=passage] [data-para]')) {
        const r = p.getBoundingClientRect()
        if (r.top < y - 40 && r.bottom > y - 20) return { x: r.left + 5, y: y - 30, w: Math.min(r.width - 10, 150) }
      }
      return null
    }, bar.y)
    expect(at).not.toBeNull()
    await page.mouse.move(at!.x, at!.y)
    await page.mouse.down()
    await page.mouse.move(at!.x + at!.w, at!.y, { steps: 5 })
    await page.mouse.up()
    await page.getByRole('button', { name: 'Add note' }).click()
    const save = (await page.getByTestId('save-note').boundingBox())!
    expect(save.y).toBeGreaterThanOrEqual(0)
    expect(save.y + save.height).toBeLessThanOrEqual(bar.y)
    await page.getByTestId('note-text').fill('bottom note')
    await page.getByTestId('note-text').press('Control+Enter')
    await expect(page.locator('.note-pin')).toHaveCount(1)
  })
}
