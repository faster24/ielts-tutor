import { useState } from 'react'
import { BookOpen, BookOpenText, MessageCircle, Mic } from 'lucide-react'
import ConversationPage from './pages/ConversationPage'
import TopicListPage from './pages/TopicListPage'
import ReadingListPage from './pages/ReadingListPage'

const pages = {
  talk: { label: 'Free talk', Icon: Mic },
  topics: { label: 'Topics', Icon: BookOpen },
  reading: { label: 'Reading', Icon: BookOpenText },
} as const

export default function App() {
  const [page, setPage] = useState<keyof typeof pages>('talk')
  return (
    <>
      <nav className="nav" aria-label="Main">
        <span className="brand">
          <MessageCircle aria-hidden size={26} strokeWidth={2.5} />
          <span>Speak</span>
        </span>
        {(Object.keys(pages) as (keyof typeof pages)[]).map((p) => {
          const { label, Icon } = pages[p]
          return (
            <button key={p} type="button" aria-current={page === p ? 'page' : undefined} onClick={() => setPage(p)}>
              <Icon aria-hidden size={18} />
              {label}
            </button>
          )
        })}
      </nav>
      {page === 'talk' ? <ConversationPage /> : page === 'topics' ? <TopicListPage /> : <ReadingListPage />}
    </>
  )
}
