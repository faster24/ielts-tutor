import { useState } from 'react'
import ConversationPage from './pages/ConversationPage'
import TopicListPage from './pages/TopicListPage'

const pages = { talk: 'Free talk', topics: 'Topics' } as const

export default function App() {
  const [page, setPage] = useState<keyof typeof pages>('talk')
  return (
    <>
      <nav className="nav" aria-label="Main">
        {(Object.keys(pages) as (keyof typeof pages)[]).map((p) => (
          <button key={p} type="button" aria-current={page === p ? 'page' : undefined} onClick={() => setPage(p)}>
            {pages[p]}
          </button>
        ))}
      </nav>
      {page === 'talk' ? <ConversationPage /> : <TopicListPage />}
    </>
  )
}
