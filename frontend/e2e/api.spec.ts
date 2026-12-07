import { expect, test } from '@playwright/test'
import fs from 'node:fs'
import path from 'node:path'

// [api] steps: runtime checks of /api/talk through the Vite proxy against real services.
const wav = fs.readFileSync(path.resolve(import.meta.dirname, 'fixtures/learner-hello.wav'))

test('health is ok through the proxy', async ({ request }) => {
  const res = await request.get('/api/health')
  expect(res.ok()).toBeTruthy()
  expect(await res.json()).toEqual({ status: 'ok' })
})

test('talk: wav in -> transcript, Claude reply, wav out', async ({ request }) => {
  const res = await request.post('/api/talk', {
    multipart: { audio: { name: 'a.wav', mimeType: 'audio/wav', buffer: wav }, history: '[]' },
  })
  expect(res.status()).toBe(200)
  const body = await res.json()
  expect(body.transcript).toMatch(/how are you/i)
  expect(body.reply.length).toBeGreaterThan(5)
  const audio = Buffer.from(body.audio, 'base64')
  expect(audio.subarray(0, 4).toString()).toBe('RIFF')
  expect(audio.length).toBeGreaterThan(24_000) // > 0.5 s of 24 kHz 16-bit audio
  test.info().annotations.push({ type: 'timingsMs', description: JSON.stringify(body.timingsMs) })
})

test('talk rejects wrong content type (415) and oversize upload (413)', async ({ request }) => {
  const wrong = await request.post('/api/talk', {
    multipart: { audio: { name: 'a.txt', mimeType: 'text/plain', buffer: Buffer.from('hello') } },
  })
  expect(wrong.status()).toBe(415)

  const big = await request.post('/api/talk', {
    multipart: { audio: { name: 'a.webm', mimeType: 'audio/webm', buffer: Buffer.alloc(2 * 1024 * 1024 + 1) } },
  })
  expect(big.status()).toBe(413)
})

test('talk rejects undecodable audio with 422 and keeps serving', async ({ request }) => {
  const res = await request.post('/api/talk', {
    multipart: { audio: { name: 'a.webm', mimeType: 'audio/webm', buffer: Buffer.from('not audio') } },
  })
  expect(res.status()).toBe(422)
  expect((await request.get('/api/health')).ok()).toBeTruthy()
})
