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
