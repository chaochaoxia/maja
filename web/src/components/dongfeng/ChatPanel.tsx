import { useEffect, useRef, useState } from 'react'
import { MessageSquareText, Send, Sparkles, Volume2, X } from 'lucide-react'
import { playQuickChatVoice, quickPhraseToChatKey } from '../../lib/sound'
import type { TableChatMessage } from '../../types/protocol'

export const QUICK_CHAT_PHRASES: string[] = [
  '碰什么碰！',
  '碰走我的亮牌了！',
  '快点吧，我等到花儿都谢了',
  '这牌怎么打啊，手气太背了',
  '各位手下留情，别点炮啊',
  '听牌了，小心放炮！',
  '别杠了，给条活路吧',
  '自摸一把，今晚加菜！',
  '好牌！这波稳了',
  '承让承让，再来一局',
]

type Props = {
  open: boolean
  messages: TableChatMessage[]
  onClose: () => void
  onSend: (text: string, quick?: boolean) => void
}

function formatChatTime(sentAt: string): string {
  const date = new Date(sentAt)
  if (Number.isNaN(date.getTime())) {
    return ''
  }
  return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', hour12: false })
}

export function ChatPanel({ open, messages, onClose, onSend }: Props) {
  const [tab, setTab] = useState<'quick' | 'history'>('quick')
  const [draft, setDraft] = useState('')
  const listRef = useRef<HTMLOListElement>(null)

  useEffect(() => {
    if (open && tab === 'history' && listRef.current) {
      listRef.current.scrollTop = listRef.current.scrollHeight
    }
  }, [open, tab, messages.length])

  if (!open) {
    return null
  }

  const submitCustom = () => {
    const cleaned = draft.trim()
    if (!cleaned) {
      return
    }
    onSend(cleaned, false)
    setDraft('')
    onClose()
  }

  const pickQuick = (phrase: string) => {
    onSend(phrase, true)
    onClose()
  }

  return (
    <div className="df-chat-backdrop" role="dialog" aria-modal="false" aria-label="牌桌聊天" onClick={onClose}>
      <section className="df-chat-panel" onClick={(event) => event.stopPropagation()}>
        <header className="df-modal-header">
          <div className="df-settings-tabs">
            <button type="button" className={tab === 'quick' ? 'is-active' : undefined} onClick={() => setTab('quick')}>
              <Sparkles size={14} aria-hidden="true" />
              <span>语音语录</span>
            </button>
            <button type="button" className={tab === 'history' ? 'is-active' : undefined} onClick={() => setTab('history')}>
              <MessageSquareText size={14} aria-hidden="true" />
              <span>消息记录{messages.length > 0 ? ` (${messages.length})` : ''}</span>
            </button>
          </div>
          <button type="button" className="df-icon-close" aria-label="关闭聊天" onClick={onClose}>
            <X size={16} />
          </button>
        </header>

        {tab === 'quick' ? (
          <div className="df-chat-quick-list" role="list" aria-label="快捷经典语录">
            {QUICK_CHAT_PHRASES.map((phrase) => (
              <button key={phrase} type="button" className="df-chat-phrase df-chat-phrase-voice" onClick={() => pickQuick(phrase)}>
                <Volume2 size={13} className="df-chat-phrase-icon" aria-hidden="true" />
                <span>{phrase}</span>
              </button>
            ))}
          </div>
        ) : (
          <ol className="df-chat-history" ref={listRef} aria-label="聊天记录">
            {messages.length === 0 ? (
              <li className="df-chat-empty">还没有发言，选一句语音语录或输入文字聊聊吧</li>
            ) : (
              messages.map((item) => {
                const hasVoice = Boolean(quickPhraseToChatKey(item.text))
                return (
                  <li key={item.id} className="df-chat-msg">
                    <div className="df-chat-msg-head">
                      <strong>{item.nickname}</strong>
                      <div className="df-chat-msg-meta">
                        {hasVoice ? (
                          <button
                            type="button"
                            className="df-chat-replay-btn"
                            aria-label={`重播语音：${item.text}`}
                            onClick={() => playQuickChatVoice(item.text)}
                          >
                            <Volume2 size={12} aria-hidden="true" />
                            <span>重播</span>
                          </button>
                        ) : null}
                        <time>{formatChatTime(item.sentAt)}</time>
                      </div>
                    </div>
                    <p>{item.text}</p>
                  </li>
                )
              })
            )}
          </ol>
        )}

        <form
          className="df-chat-composer"
          onSubmit={(event) => {
            event.preventDefault()
            submitCustom()
          }}
        >
          <input
            aria-label="聊天输入框"
            placeholder="输入文字，回车发送…"
            maxLength={60}
            value={draft}
            onChange={(event) => setDraft(event.target.value)}
          />
          <button type="submit" className="df-chat-send" disabled={draft.trim() === ''} aria-label="发送消息">
            <Send size={14} aria-hidden="true" />
            <span>发送</span>
          </button>
        </form>
      </section>
    </div>
  )
}
