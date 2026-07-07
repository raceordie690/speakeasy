import { useRef, useState } from 'react'
import { useAssistantChat } from '../../api/hooks'
import type { ChatMessage, SimSummary } from '../../api/types'
import { useEditor } from '../../state/editor'
import { Spinner } from '../ui'

/** Collapsible design-tradeoff chat. Each request carries the current
 * design state so replies are grounded in the live simulation. */
export function AssistantPanel({ summary }: { summary?: SimSummary }) {
  const { driver, box, name } = useEditor()
  const chat = useAssistantChat()
  const [open, setOpen] = useState(false)
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [input, setInput] = useState('')
  const listRef = useRef<HTMLDivElement>(null)

  const send = () => {
    const content = input.trim()
    if (!content || chat.isPending) return
    const next: ChatMessage[] = [...messages, { role: 'user', content }]
    setMessages(next)
    setInput('')
    chat.mutate(
      {
        messages: next,
        design_context: { design_name: name, driver, box, summary },
      },
      {
        onSuccess: (r) => {
          setMessages([...next, { role: 'assistant', content: r.reply }])
          setTimeout(() => listRef.current?.scrollTo({ top: 1e6 }), 0)
        },
      },
    )
  }

  return (
    <section className="card p-4">
      <button
        className="flex w-full items-center justify-between"
        onClick={() => setOpen((v) => !v)}
        aria-expanded={open}
      >
        <h2 className="text-sm font-semibold">Design assistant</h2>
        <span className="text-xs text-muted">{open ? 'Hide' : 'Ask about tradeoffs'}</span>
      </button>

      {open && (
        <div className="mt-3 flex flex-col gap-2">
          <div ref={listRef} className="max-h-64 space-y-2 overflow-y-auto">
            {messages.length === 0 && (
              <p className="text-xs text-muted">
                Ask anything about this design — “How do I get a lower F3?”,
                “Is this box too small for the driver?”. The assistant sees your
                current parameters and simulation results.
              </p>
            )}
            {messages.map((mesg, i) => (
              <div
                key={i}
                className={`rounded-lg px-3 py-2 text-sm ${
                  mesg.role === 'user' ? 'bg-accent/15 text-ink' : 'bg-raised text-ink-2'
                }`}
              >
                {mesg.content}
              </div>
            ))}
            {chat.isPending && (
              <div className="flex items-center gap-2 px-3 py-2 text-xs text-muted">
                <Spinner /> thinking…
              </div>
            )}
            {chat.error && (
              <p className="px-1 text-xs text-critical">{(chat.error as Error).message}</p>
            )}
          </div>
          <form
            className="flex gap-2"
            onSubmit={(e) => {
              e.preventDefault()
              send()
            }}
          >
            <input
              className="input"
              placeholder="Ask about this design…"
              value={input}
              onChange={(e) => setInput(e.target.value)}
            />
            <button className="btn-primary shrink-0" type="submit" disabled={chat.isPending || !input.trim()}>
              Send
            </button>
          </form>
        </div>
      )}
    </section>
  )
}
