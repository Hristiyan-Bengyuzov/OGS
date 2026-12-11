import { api } from '@/api/client'
import { sessionStore } from '@/api/token'
import type { DashboardEvent } from '@/api/types'

// GET /admin/events is a Server-Sent Events stream that needs the Authorization header,
// which EventSource cannot send. So it is read with fetch and parsed here.
// Returns a function that closes the stream.
export function subscribeDashboard(
  onEvent: (event: DashboardEvent) => void,
  onError?: (error: unknown) => void,
): () => void {
  const controller = new AbortController()

  ;(async () => {
    const response = await fetch(`${api.defaults.baseURL}/admin/events`, {
      headers: { Accept: 'text/event-stream', Authorization: `Bearer ${sessionStore.get()?.token ?? ''}` },
      signal: controller.signal,
    })
    if (!response.ok || !response.body) throw new Error(`Dashboard stream failed (${response.status})`)

    const reader = response.body.pipeThrough(new TextDecoderStream()).getReader()
    let buffer = ''
    for (;;) {
      const { value, done } = await reader.read()
      if (done) break
      buffer += value
      let end: number
      while ((end = buffer.indexOf('\n\n')) !== -1) {
        const block = buffer.slice(0, end)
        buffer = buffer.slice(end + 2)
        let type = 'message'
        const data: string[] = []
        for (const line of block.split('\n')) {
          if (line.startsWith('event:')) type = line.slice(6).trim()
          else if (line.startsWith('data:')) data.push(line.slice(5).trimStart())
        }
        if (data.length) onEvent({ type, data: JSON.parse(data.join('\n')) } as DashboardEvent)
      }
    }
  })().catch((error) => {
    if (!controller.signal.aborted) onError?.(error)
  })

  return () => controller.abort()
}
