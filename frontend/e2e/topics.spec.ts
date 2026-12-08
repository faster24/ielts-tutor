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
  await page.getByTestId('topic-list').getByRole('button', { name: /Hometown/ }).click()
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
  await page.getByTestId('topic-list').getByRole('button', { name: /Hometown/ }).click()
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
  expect(body.followUp).toBeUndefined() // follow-ups are scripted in the browser now
  test.info().annotations.push({ type: 'timingsMs', description: JSON.stringify(body.timingsMs) })
  const bad = await request.post('/api/topics/hometown/answers', { multipart: { qid: 'q99', audio } })
  expect(bad.status()).toBe(404)
})

// async-answers + scripted follow-up: no waiting between questions; uploads finish in the background.
test('session ui: no wait between questions, scripted follow-up on short answers, report, history', async ({ page }) => {
  test.setTimeout(600_000)
  await page.goto('/')
  await page.getByRole('button', { name: 'Topics' }).click()
  await page.getByTestId('topic-list').getByRole('button', { name: /Weather/ }).click()
  await page.getByTestId('open-test').click()
  const started = Date.now()
  await page.getByTestId('start-test').click()
  const session = page.getByTestId('session')
  const questions = 5
  const answerFor = async (ms: number) => {
    await expect(session).toHaveAttribute('data-phase', 'answering') // examiner audio played, recording started
    await expect(page.getByTestId('timer')).toContainText('s left')
    await page.waitForTimeout(ms) // fake mic plays the fixture sentence
    await page.getByTestId('done-button').click()
  }
  for (let i = 1; i <= questions; i++) {
    await expect(page.getByText(`Question ${i} of ${questions}`)).toBeVisible({ timeout: 3_000 }) // no transcription wait
    await expect(page.getByTestId('follow-up-label')).toBeHidden()
    if (i === 1) {
      await expect(session).toHaveAttribute('data-phase', 'answering')
      await page.getByTestId('repeat-question').click() // discards the partial answer and asks again
    }
    await answerFor(5_000) // under 8 s -> the examiner asks one scripted follow-up straight away
    await expect(page.getByTestId('follow-up-label')).toBeVisible({ timeout: 3_000 })
    await expect(page.getByTestId('question-text')).toHaveText(/^(Why is that\?|Can you tell me a bit more about that\?|Why do you think so\?)$/)
    await answerFor(5_000)
  }
  // Remaining background transcriptions finish, then Claude scores the whole test.
  await expect(session).toHaveAttribute('data-phase', /finishing|scoring|report/, { timeout: 5_000 })
  await expect(session).toHaveAttribute('data-phase', 'report', { timeout: 300_000 })
  test.info().annotations.push({ type: 'sessionMs', description: String(Date.now() - started) })
  await expect(page.getByTestId('overall-band')).toHaveText(/^\d\.[05]$/)
  for (const key of ['fc', 'lr', 'gra', 'p']) await expect(page.getByTestId(`criterion-${key}`)).toBeVisible()
  await expect(page.getByTestId('report-answer')).toHaveCount(questions * 2)
  await expect(page.getByTestId('report-answer').first()).toContainText(/how are you/i)
  await expect(page.getByTestId('report-answer').nth(1)).toContainText('Follow-up: ')
  await expect(page.getByTestId('report')).toContainText('not an official IELTS score')
  const overall = await page.getByTestId('overall-band').textContent()

  // session-history: the test is saved; the topic list shows its band, also after a reload, and reopens the report.
  await page.getByRole('button', { name: '← Leave test' }).click()
  await page.getByRole('button', { name: '← All topics' }).click()
  await expect(page.getByTestId('last-band-weather')).toHaveText(`Last band ${overall} · `)
  await page.reload()
  await page.getByRole('button', { name: 'Topics' }).click()
  await expect(page.getByTestId('last-band-weather')).toContainText(`Last band ${overall}`)
  await page.getByTestId('past-test').first().click()
  await expect(page.getByTestId('overall-band')).toHaveText(overall!)
  await expect(page.getByTestId('report-answer')).toHaveCount(questions * 2)
})

test('session ui: a background answer that fails is re-asked at the end', async ({ page }) => {
  test.setTimeout(600_000)
  let calls = 0
  await page.route('**/api/topics/*/answers', (route) =>
    ++calls === 2 // the second answer "could not be heard"
      ? route.fulfill({ status: 422, contentType: 'application/json', body: '{"error":"no speech detected, please try again"}' })
      : route.continue(),
  )
  await page.goto('/')
  await page.getByRole('button', { name: 'Topics' }).click()
  await page.getByTestId('topic-list').getByRole('button', { name: /Hometown/ }).click()
  await page.getByTestId('open-test').click()
  await page.getByTestId('start-test').click()
  const session = page.getByTestId('session')
  for (let i = 1; i <= 5; i++) {
    await expect(page.getByText(`Question ${i} of 5`)).toBeVisible({ timeout: 3_000 })
    await expect(session).toHaveAttribute('data-phase', 'answering')
    await page.waitForTimeout(8_500) // 8 s or longer: no follow-up
    await page.getByTestId('done-button').click()
  }
  await expect(page.getByTestId('review')).toContainText("We couldn't hear 1 answer", { timeout: 300_000 })
  await expect(page.getByTestId('failed-answer')).toContainText(/no speech detected/)
  await page.getByTestId('reask').click()
  await expect(page.getByText('Question 2 of 5')).toBeVisible()
  await expect(session).toHaveAttribute('data-phase', 'answering')
  await page.waitForTimeout(8_500)
  await page.getByTestId('done-button').click()
  await expect(session).toHaveAttribute('data-phase', 'report', { timeout: 300_000 })
  await expect(page.getByTestId('report-answer')).toHaveCount(5)
})

// scripted follow-up lines: list + cached audio; unknown -> 404
test('follow-up api: scripted lines with audio', async ({ request }) => {
  const lines = await (await request.get('/api/followups')).json()
  expect(lines).toEqual(['Why is that?', 'Can you tell me a bit more about that?', 'Why do you think so?'])
  const audio = await request.get('/api/followups/0/audio')
  expect(audio.headers()['content-type']).toBe('audio/wav')
  expect((await audio.body()).subarray(0, 4).toString()).toBe('RIFF')
  expect((await request.get('/api/followups/9/audio')).status()).toBe(404)
})

// band-score: [api] authored answers -> 4 criterion bands, IELTS-rounded overall, one note + better answer per answer.
test('score api: answers -> bands, overall, notes; bad input -> 400', async ({ request }) => {
  test.setTimeout(300_000)
  const f = (words: number, wpm: number) => ({ words, spanS: (words / wpm) * 60, wpm, longPauses: 1, meanPauseS: 0.3, meanConfidence: 0.85, lowConfidence: [] })
  const answers = [
    { qid: 'q1', isFollowUp: false, question: '', transcript: 'I am from Mandalay, it is a big city in the middle of Myanmar, very hot in summer but the people are friendly.', features: f(24, 110) },
    { qid: 'q2', isFollowUp: false, question: '', transcript: 'I like the food most. There are many tea shops and you can eat mohinga every morning with friends.', features: f(20, 105) },
    { qid: 'q3', isFollowUp: false, question: '', transcript: 'Yes, it changed a lot. Before there was few buildings, now many new shopping mall.', features: f(15, 90) },
  ]
  const res = await request.post('/api/topics/hometown/score', { data: { answers } })
  expect(res.status()).toBe(200)
  const rep = await res.json()
  expect(rep.criteria.map((c: { key: string }) => c.key)).toEqual(['fc', 'lr', 'gra', 'p'])
  for (const c of rep.criteria) {
    expect(Number.isInteger(c.band) && c.band >= 0 && c.band <= 9).toBeTruthy()
    expect(c.reason.length).toBeGreaterThan(5)
  }
  const bands = rep.criteria.map((c: { band: number }) => c.band)
  const mean = bands.reduce((a: number, b: number) => a + b, 0) / 4
  expect(Math.abs(rep.overall - mean)).toBeLessThanOrEqual(0.25)
  expect(rep.answers).toHaveLength(3)
  expect(rep.answers[0].question).toBe('Where is your hometown?')
  for (const a of rep.answers) expect(a.better.length).toBeGreaterThan(20)
  test.info().annotations.push({ type: 'report', description: JSON.stringify({ overall: rep.overall, bands }) })
  // session-history: saved, listed newest first, and served back unchanged
  expect(rep.sessionId).toBeGreaterThan(0)
  const list = await (await request.get('/api/sessions')).json()
  expect(list[0]).toMatchObject({ id: rep.sessionId, topicId: 'hometown', topicTitle: 'Hometown', overall: rep.overall })
  expect(await (await request.get(`/api/sessions/${rep.sessionId}`)).json()).toEqual({ ...rep, sessionId: undefined }) // saved before the id existed
  expect((await request.get('/api/sessions/999999999')).status()).toBe(404)
  expect((await request.post('/api/topics/hometown/score', { data: { answers: [] } })).status()).toBe(400)
})
