import { expect, test } from '@playwright/test'

// topic-list: [api] list + detail + 404, [ui] list and open a topic.
test('topics api: list, detail, unknown -> 404', async ({ request }) => {
  const list = await (await request.get('/api/topics')).json()
  expect(list).toHaveLength(10)
  expect(list).toContainEqual({ id: 'hometown', title: 'Hometown', questionCount: 5 })
  const one = await (await request.get('/api/topics/hometown')).json()
  expect(one.questions[0]).toEqual({ id: 'q1', text: 'Where is your hometown?' })
  expect((await request.get('/api/topics/nope')).status()).toBe(404)
})

test('topics ui: list shows, opening a topic shows its questions', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'Topics' }).click()
  await expect(page.getByTestId('topic-list').getByRole('listitem')).toHaveCount(10)
  await page.getByRole('button', { name: /Hometown/ }).click()
  await expect(page.getByTestId('topic-detail')).toContainText('Where is your hometown?')
  await page.getByRole('button', { name: '← All topics' }).click()
  await expect(page.getByTestId('topic-list')).toBeVisible()
})

// question-audio: [api] wav + cache + 404, [ui] play button.
test('question audio: wav, second call cached, unknown -> 404', async ({ request }) => {
  const url = '/api/topics/weather/questions/q2/audio'
  let t = Date.now()
  const first = await request.get(url)
  const coldMs = Date.now() - t
  expect(first.status()).toBe(200)
  expect(first.headers()['content-type']).toBe('audio/wav')
  const wav = await first.body()
  expect(wav.subarray(0, 4).toString()).toBe('RIFF')
  t = Date.now()
  const second = await request.get(url)
  const cachedMs = Date.now() - t
  expect(await second.body()).toEqual(wav)
  expect(cachedMs).toBeLessThan(100)
  test.info().annotations.push({ type: 'timingsMs', description: JSON.stringify({ coldMs, cachedMs }) })
  expect((await request.get('/api/topics/weather/questions/q99/audio')).status()).toBe(404)
  expect((await request.get('/api/topics/nope/questions/q1/audio')).status()).toBe(404)
})

test('question audio ui: play button plays the question', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'Topics' }).click()
  await page.getByRole('button', { name: /Hometown/ }).click()
  await page.getByRole('button', { name: 'Play question q1' }).click()
  const audio = page.getByTestId('question-audio')
  await expect(audio).toHaveJSProperty('paused', false)
  const duration = await audio.evaluate(
    (el) =>
      new Promise<number>((resolve) => {
        const a = el as HTMLAudioElement
        if (a.readyState >= 1) resolve(a.duration)
        else a.addEventListener('loadedmetadata', () => resolve(a.duration), { once: true })
      }),
  )
  expect(duration).toBeGreaterThan(0.5)
})
