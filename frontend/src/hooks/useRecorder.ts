import { useRef, useState } from 'react'

export const MAX_RECORD_MS = 15_000 // backend rejects longer audio

/** Microphone recorder producing a webm/opus Blob. Auto-stops at maxMs; cancel() stops without calling onDone. */
export function useRecorder(onDone: (audio: Blob) => void, maxMs = MAX_RECORD_MS) {
  const [recording, setRecording] = useState(false)
  const recorder = useRef<MediaRecorder | null>(null)
  const timer = useRef<number | undefined>(undefined)
  const cancelled = useRef(false)

  async function start() {
    const stream = await navigator.mediaDevices.getUserMedia({ audio: true })
    const mimeType = MediaRecorder.isTypeSupported('audio/webm;codecs=opus') ? 'audio/webm;codecs=opus' : ''
    const rec = new MediaRecorder(stream, mimeType ? { mimeType } : undefined)
    const chunks: Blob[] = []
    cancelled.current = false
    rec.ondataavailable = (e) => e.data.size && chunks.push(e.data)
    rec.onstop = () => {
      stream.getTracks().forEach((t) => t.stop())
      window.clearTimeout(timer.current)
      setRecording(false)
      if (!cancelled.current) onDone(new Blob(chunks, { type: rec.mimeType || 'audio/webm' }))
    }
    rec.start()
    recorder.current = rec
    setRecording(true)
    timer.current = window.setTimeout(() => rec.state === 'recording' && rec.stop(), maxMs)
  }

  function stop() {
    if (recorder.current?.state === 'recording') recorder.current.stop()
  }

  function cancel() {
    cancelled.current = true
    stop()
  }

  return { recording, start, stop, cancel }
}
