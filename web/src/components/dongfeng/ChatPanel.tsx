import { useEffect, useRef, useState } from 'react'
import { MessageSquareText, Send, Sparkles, Volume2, X } from 'lucide-react'
import { playQuickChatVoice, playRecordedVoice, quickPhraseToChatKey } from '../../lib/sound'
import type { TableChatMessage } from '../../types/protocol'

export const QUICK_CHAT_PHRASES: string[] = [
  // 1 字
  '嬲',
  '啦',
  // 2 字
  '赢料',
  '哦是',
  '理吕',
  '呃哦',
  '输吕',
  '微浓',
  '物浪',
  '白事',
  '红事',
  '吕起',
  // 4 字
  '我回去了',
  '我不玩了',
  '做法开始',
  '做法结束',
  // 5 字
  '你要起家吗',
  '碰什么碰！',
  // 6 字
  '都被李总赢克',
  // 7 字及以上
  '好牌！这波稳了',
  '碰走我的亮牌了！',
  '听牌了，小心放炮！',
  '别杠了，给条活路吧',
  '承让承让，再来一局',
  '自摸一把，今晚加菜！',
  '快点吧，我等到花儿都谢了',
  '各位手下留情，别点炮啊',
  '这牌怎么打啊，手气太背了',
].sort((a, b) => a.length - b.length)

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
              <li className="df-chat-empty">暂无消息</li>
            ) : (
              messages.map((item) => {
                const hasQuickVoice = Boolean(quickPhraseToChatKey(item.text))
                const hasRecordedVoice = Boolean(item.audioUrl)
                const secLabel = hasRecordedVoice
                  ? `${Math.max(1, Math.round((item.audioDurationMs ?? 1000) / 1000))}"`
                  : ''
                return (
                  <li key={item.id} className="df-chat-msg">
                    <div className="df-chat-msg-head">
                      <strong>{item.nickname}</strong>
                      <div className="df-chat-msg-meta">
                        {hasRecordedVoice ? (
                          <button
                            type="button"
                            className="df-chat-replay-btn"
                            aria-label={`播放语音 ${secLabel}`}
                            onClick={() => playRecordedVoice(item.audioUrl!)}
                          >
                            <Volume2 size={12} aria-hidden="true" />
                            <span>播放 {secLabel}</span>
                          </button>
                        ) : hasQuickVoice ? (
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
