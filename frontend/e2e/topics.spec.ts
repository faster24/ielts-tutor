import { expect, test } from '@playwright/test'
import fs from 'node:fs'
import path from 'node:path'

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

// topic-answer: [api] wav answer -> transcript + features; [ui] full session through all questions.
test('answer api: wav -> transcript and features; unknown question -> 404', async ({ request }) => {
  const wav = fs.readFileSync(path.resolve(import.meta.dirname, 'fixtures/learner-hello.wav'))
  const audio = { name: 'a.wav', mimeType: 'audio/wav', buffer: wav }
  const res = await request.post('/api/topics/hometown/answers', { multipart: { qid: 'q1', audio } })
  expect(res.status()).toBe(200)
  const body = await res.json()
  expect(body.qid).toBe('q1')
  expect(body.transcript).toMatch(/how are you/i)
  expect(body.features.words).toBeGreaterThan(5)
  expect(body.features.wpm).toBeGreaterThan(60)
  expect(body.features.meanConfidence).toBeGreaterThan(0.5)
  test.info().annotations.push({ type: 'timingsMs', description: JSON.stringify(body.timingsMs) })
  const bad = await request.post('/api/topics/hometown/answers', { multipart: { qid: 'q99', audio } })
  expect(bad.status()).toBe(404)
})

test('session ui: examiner asks every question, learner answers, repeat works, transcripts at end', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'Topics' }).click()
  await page.getByRole('button', { name: /Weather/ }).click()
  await page.getByTestId('open-test').click()
  await page.getByTestId('start-test').click()
  const session = page.getByTestId('session')
  const questions = 5
  for (let i = 1; i <= questions; i++) {
    await expect(page.getByText(`Question ${i} of ${questions}`)).toBeVisible()
    await expect(session).toHaveAttribute('data-phase', 'answering') // question audio played, recording started
    await expect(page.getByTestId('timer')).toContainText('s left')
    if (i === 1) {
      await page.getByTestId('repeat-question').click() // discards the partial answer and asks again
      await expect(session).toHaveAttribute('data-phase', 'answering')
    }
    await page.waitForTimeout(5_000) // fake mic plays the fixture sentence
    await page.getByTestId('done-button').click()
    if (i === 1) await expect(page.getByTestId('session-status')).toContainText(/Listening back to your answer… \d+ s \(usually about \d+ s\)/)
  }
  await expect(session).toHaveAttribute('data-phase', 'done')
  await expect(page.getByTestId('answer')).toHaveCount(questions)
  await expect(page.getByTestId('answer').first()).toContainText(/how are you/i)
})
