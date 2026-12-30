import { useCallback, useEffect, useRef, useState } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'
import {
  ArrowLeft,
  Check,
  Copy,
  Keyboard,
  MessageSquare,
  Mic,
  Search,
  Send,
  UserPlus,
  Users,
  Volume2,
  X,
} from 'lucide-react'
import { readAuthUser } from '../../app/auth-context'
import { readSession, writeSession } from '../../app/session-context'
import * as api from '../../lib/api'
import { playRecordedVoice } from '../../lib/sound'
import { SOCIAL_EVENTS } from '../../lib/userSocket'
import type { DirectMessage, FriendProfile, FriendRequestItem } from '../../types/protocol'
import { avatarImageSrc } from './avatars'
import { HoldToTalkButton } from './HoldToTalkButton'
import { mapJoinInviteError } from './RoomInviteToast'

type Props = {
  open: boolean
  initialFriendUserId?: string | null
  onClose: () => void
  onBadgeChange?: (totalUnread: number) => void
}

type TabKey = 'friends' | 'requests' | 'add'

function formatMsgTime(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  return d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', hour12: false })
}

export function FriendsModal({ open, initialFriendUserId = null, onClose, onBadgeChange }: Props) {
  const navigate = useNavigate()
  const location = useLocation()
  const authUser = readAuthUser()

  const [tab, setTab] = useState<TabKey>('friends')
  const [friends, setFriends] = useState<FriendProfile[]>([])
  const [requests, setRequests] = useState<FriendRequestItem[]>([])
  const [selectedFriendId, setSelectedFriendId] = useState<string | null>(initialFriendUserId)
  const [messages, setMessages] = useState<DirectMessage[]>([])
  const [draft, setDraft] = useState('')
  const [voiceInputMode, setVoiceInputMode] = useState(false)
  const [searchQuery, setSearchQuery] = useState('')
  const [searchResult, setSearchResult] = useState<FriendProfile | null>(null)
  const [searchError, setSearchError] = useState('')
  const [actionNotice, setActionNotice] = useState('')
  const [copiedCode, setCopiedCode] = useState(false)
  const [loading, setLoading] = useState(false)
  const [sending, setSending] = useState(false)
  const msgEndRef = useRef<HTMLDivElement>(null)

  const refreshFriends = useCallback(async () => {
    if (!readAuthUser()) return
    try {
      const resp = await api.fetchFriends()
      setFriends(resp.friends)
      setRequests(resp.requests)
      const totalUnread =
        resp.requests.length + resp.friends.reduce((sum, item) => sum + (item.unreadCount ?? 0), 0)
      onBadgeChange?.(totalUnread)
    } catch {
      // ignore transient errors
    }
  }, [onBadgeChange])

  const loadConversation = useCallback(async (friendUserId: string) => {
    setLoading(true)
    setActionNotice('')
    try {
      const list = await api.fetchDirectMessages(friendUserId, 80)
      setMessages(list)
      setFriends((prev) => prev.map((f) => (f.userId === friendUserId ? { ...f, unreadCount: 0 } : f)))
    } catch (err) {
      setActionNotice(err instanceof Error ? err.message : '加载聊天记录失败')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    if (!open) return
    void refreshFriends()
    if (initialFriendUserId) {
      setTab('friends')
      setSelectedFriendId(initialFriendUserId)
      void loadConversation(initialFriendUserId)
    }
  }, [open, initialFriendUserId, refreshFriends, loadConversation])

  useEffect(() => {
    if (!open) return
    const onDM = (event: Event) => {
      const msg = (event as CustomEvent<DirectMessage>).detail
      if (!msg) return
      if (selectedFriendId && (msg.senderId === selectedFriendId || msg.receiverId === selectedFriendId)) {
        setMessages((prev) => (prev.some((m) => m.id === msg.id) ? prev : [...prev, msg]))
        if (msg.senderId === selectedFriendId) {
          void api.fetchDirectMessages(selectedFriendId, 1).catch(() => {})
        }
      }
      void refreshFriends()
    }
    const onFriendUpdate = () => {
      void refreshFriends()
    }
    window.addEventListener(SOCIAL_EVENTS.DM_MESSAGE, onDM)
    window.addEventListener(SOCIAL_EVENTS.FRIEND_REQUEST, onFriendUpdate)
    window.addEventListener(SOCIAL_EVENTS.FRIEND_ACCEPTED, onFriendUpdate)
    return () => {
      window.removeEventListener(SOCIAL_EVENTS.DM_MESSAGE, onDM)
      window.removeEventListener(SOCIAL_EVENTS.FRIEND_REQUEST, onFriendUpdate)
      window.removeEventListener(SOCIAL_EVENTS.FRIEND_ACCEPTED, onFriendUpdate)
    }
  }, [open, selectedFriendId, refreshFriends])

  useEffect(() => {
    msgEndRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages.length, selectedFriendId])

  if (!open || !authUser) {
    return null
  }

  const selectedFriend = friends.find((f) => f.userId === selectedFriendId) ?? null

  const handleCopyFriendCode = async () => {
    if (!authUser.friendCode) return
    try {
      await navigator.clipboard?.writeText(authUser.friendCode)
      setCopiedCode(true)
      window.setTimeout(() => setCopiedCode(false), 1600)
    } catch {
      // ignore
    }
  }

  const handleSearch = async () => {
    const q = searchQuery.trim()
    if (!q) {
      setSearchError('请输入 6 位好友号或登录账号')
      return
    }
    setSearchError('')
    setSearchResult(null)
    try {
      const found = await api.searchFriend(q)
      setSearchResult(found)
    } catch (err) {
      setSearchError(err instanceof Error ? err.message : '未找到该用户')
    }
  }

  const handleSendRequest = async (targetUserId: string) => {
    setActionNotice('')
    try {
      const res = await api.sendFriendRequest(targetUserId)
      if (res.autoAccepted) {
        setActionNotice('已互相添加为好友')
        if (searchResult?.userId === targetUserId) {
          setSearchResult({ ...searchResult, relation: 'friend' })
        }
        await refreshFriends()
      } else {
        setActionNotice('好友申请已发送')
        if (searchResult?.userId === targetUserId) {
          setSearchResult({ ...searchResult, relation: 'outgoing_pending' })
        }
      }
    } catch (err) {
      setActionNotice(err instanceof Error ? err.message : '发送申请失败')
    }
  }

  const handleRespondRequest = async (fromUserId: string, accept: boolean) => {
    setActionNotice('')
    try {
      await api.respondFriendRequest(fromUserId, accept)
      await refreshFriends()
    } catch (err) {
      setActionNotice(err instanceof Error ? err.message : '处理失败')
    }
  }

  const handleSelectFriend = (friend: FriendProfile) => {
    setSelectedFriendId(friend.userId)
    void loadConversation(friend.userId)
  }

  const handleSendText = async () => {
    if (!selectedFriend || !draft.trim() || sending) return
    setSending(true)
    setActionNotice('')
    try {
      const msg = await api.sendDirectMessage(selectedFriend.userId, {
        msgType: 'text',
        content: draft.trim(),
      })
      setMessages((prev) => [...prev, msg])
      setDraft('')
      void refreshFriends()
    } catch (err) {
      setActionNotice(err instanceof Error ? err.message : '发送失败')
    } finally {
      setSending(false)
    }
  }

  const handleSendVoice = async (clip: { audioUrl: string; durationMs: number }) => {
    if (!selectedFriend) return
    setActionNotice('')
    try {
      const msg = await api.sendDirectMessage(selectedFriend.userId, {
        msgType: 'voice',
        audioUrl: clip.audioUrl,
        audioDurationMs: clip.durationMs,
      })
      setMessages((prev) => [...prev, msg])
      void refreshFriends()
    } catch (err) {
      setActionNotice(err instanceof Error ? err.message : '语音发送失败')
    }
  }

  const handleJoinFromCard = async (msg: DirectMessage) => {
    if (!msg.roomCode && !msg.joinCode) return
    const targetCode = msg.joinCode || msg.roomCode || ''
    const currentSession = readSession()
    if (
      currentSession &&
      (currentSession.roomCode === msg.roomCode || currentSession.roomCode === msg.joinCode)
    ) {
      setActionNotice('你已在当前牌局中')
      if (!location.pathname.includes(`/room/${currentSession.roomCode}`)) {
        onClose()
        navigate(`/room/${currentSession.roomCode}/waiting`)
      }
      return
    }
    setActionNotice('')
    try {
      const active = await api
        .fetchActiveRoom(
          currentSession?.roomCode && currentSession?.playerToken
            ? { roomCode: currentSession.roomCode, playerToken: currentSession.playerToken }
            : undefined,
        )
        .catch(() => null)
      if (active && active.roomCode === msg.roomCode) {
        setActionNotice('你已在当前牌局中')
        onClose()
        navigate(active.status === 'playing' ? `/room/${active.roomCode}/table` : `/room/${active.roomCode}/waiting`)
        return
      }
      // 先校验目标房间状态（未满员、未开局、未解散），避免误退原候场室
      try {
        const targetRoom = await api.getRoom(targetCode)
        if (targetRoom.status !== 'waiting') {
          setActionNotice('该房间已开局或已结束，无法加入')
          return
        }
        const occupied = targetRoom.seats.filter((s) => Boolean(s.playerId)).length
        if (occupied >= targetRoom.seats.length) {
          setActionNotice('该房间已满员，无法加入')
          return
        }
      } catch {
        setActionNotice('该房间已解散或已失效')
        return
      }

      if (active && active.roomCode !== msg.roomCode) {
        if (active.status === 'playing') {
          setActionNotice('你当前正在另一场牌局中，请先完成或退出原牌局')
          return
        }
        if (active.status === 'waiting' && active.playerToken) {
          try {
            await api.leaveRoom(active.roomCode, active.playerToken)
          } catch (leaveErr) {
            const leaveMsg = leaveErr instanceof Error ? leaveErr.message : ''
            if (leaveMsg.includes('owner must dismiss')) {
              setActionNotice('你是原候场室房主且房内有其他玩家，请先转让房主或解散原房间')
              return
            }
          }
        }
      }
      const joined = await api.joinRoom({
        roomCode: targetCode,
        nickname: authUser.nickname,
        avatar: authUser.avatar,
      })
      writeSession({
        roomCode: joined.room.roomCode,
        playerId: joined.playerId,
        playerToken: joined.playerToken,
      })
      onClose()
      navigate(`/room/${joined.room.roomCode}/waiting`, {
        state: { totalRounds: joined.room.totalRounds, nickname: authUser.nickname },
      })
    } catch (err) {
      setActionNotice(mapJoinInviteError(err instanceof Error ? err.message : '加入失败'))
    }
  }

  return (
    <div
      className="df-modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-label="好友中心"
      onClick={onClose}
    >
      <div
        className={`df-modal-panel df-friends-modal${selectedFriend ? ' has-active-chat' : ''}`}
        onClick={(event) => event.stopPropagation()}
      >
        <header className="df-modal-header df-friends-header">
          <div className="df-download-title">
            <Users size={16} aria-hidden="true" />
            <h3>好友中心</h3>
          </div>
          {authUser.friendCode ? (
            <button
              type="button"
              className="df-friend-code-pill"
              onClick={() => void handleCopyFriendCode()}
              title="点击复制好友号"
            >
              <span>好友号 {authUser.friendCode}</span>
              {copiedCode ? <Check size={12} aria-hidden="true" /> : <Copy size={12} aria-hidden="true" />}
            </button>
          ) : null}
          <button type="button" className="df-icon-close" aria-label="关闭好友中心" onClick={onClose}>
            <X size={18} />
          </button>
        </header>

        <div className="df-friends-split">
          {/* Left Pane: Tabs + List/Requests/Search */}
          <aside className="df-friends-sidebar">
            <div className="df-friends-tabs" role="tablist">
              <button
                type="button"
                role="tab"
                aria-selected={tab === 'friends'}
                className={tab === 'friends' ? 'is-active' : undefined}
                onClick={() => setTab('friends')}
              >
                好友 ({friends.length})
              </button>
              <button
                type="button"
                role="tab"
                aria-selected={tab === 'requests'}
                className={tab === 'requests' ? 'is-active' : undefined}
                onClick={() => setTab('requests')}
              >
                申请
                {requests.length > 0 ? <em className="df-friends-badge">{requests.length}</em> : null}
              </button>
              <button
                type="button"
                role="tab"
                aria-selected={tab === 'add'}
                className={tab === 'add' ? 'is-active' : undefined}
                onClick={() => setTab('add')}
              >
                添加
              </button>
            </div>

            {tab === 'friends' ? (
              <div className="df-friends-list">
                {friends.length === 0 ? (
                  <div className="df-friends-empty">
                    <p>暂无好友</p>
                    <button type="button" className="df-btn df-btn-secondary" onClick={() => setTab('add')}>
                      <UserPlus size={14} aria-hidden="true" />
                      <span>添加好友</span>
                    </button>
                  </div>
                ) : (
                  friends.map((friend) => {
                    const ava = avatarImageSrc(friend.avatar)
                    const active = friend.userId === selectedFriendId
                    return (
                      <button
                        key={friend.userId}
                        type="button"
                        className={`df-friend-row${active ? ' is-selected' : ''}`}
                        onClick={() => handleSelectFriend(friend)}
                      >
                        <span className="df-friend-ava">
                          {ava ? <img src={ava} alt={friend.nickname} draggable={false} /> : friend.nickname.slice(0, 1)}
                          <i className={friend.online ? 'df-online-dot is-on' : 'df-online-dot'} />
                        </span>
                        <span className="df-friend-info">
                          <strong>
                            {friend.nickname}
                            <em>#{friend.friendCode}</em>
                          </strong>
                          <small>
                            {friend.lastMessage
                              ? friend.lastMessage
                              : friend.inGame
                                ? '对局中'
                                : friend.online
                                  ? '在线'
                                  : '离线'}
                          </small>
                        </span>
                        {(friend.unreadCount ?? 0) > 0 ? (
                          <span className="df-friends-badge">{friend.unreadCount}</span>
                        ) : null}
                      </button>
                    )
                  })
                )}
              </div>
            ) : null}

            {tab === 'requests' ? (
              <div className="df-friends-list">
                {requests.length === 0 ? (
                  <div className="df-friends-empty">
                    <p>暂无新的好友申请</p>
                  </div>
                ) : (
                  requests.map((req) => {
                    const ava = avatarImageSrc(req.avatar)
                    return (
                      <div key={req.fromUserId} className="df-friend-req-row">
                        <span className="df-friend-ava">
                          {ava ? <img src={ava} alt={req.nickname} draggable={false} /> : req.nickname.slice(0, 1)}
                        </span>
                        <div className="df-friend-info">
                          <strong>
                            {req.nickname}
                            <em>#{req.friendCode}</em>
                          </strong>
                          <small>请求添加你为好友</small>
                        </div>
                        <div className="df-friend-req-actions">
                          <button
                            type="button"
                            className="df-bot-add-btn"
                            onClick={() => void handleRespondRequest(req.fromUserId, true)}
                          >
                            同意
                          </button>
                          <button
                            type="button"
                            className="df-bot-remove-btn"
                            onClick={() => void handleRespondRequest(req.fromUserId, false)}
                          >
                            拒绝
                          </button>
                        </div>
                      </div>
                    )
                  })
                )}
              </div>
            ) : null}

            {tab === 'add' ? (
              <div className="df-friends-add-pane">
                <div className="df-friends-search-row">
                  <input
                    type="text"
                    value={searchQuery}
                    placeholder="输入 6 位好友号或账号"
                    onChange={(e) => setSearchQuery(e.target.value)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter') void handleSearch()
                    }}
                  />
                  <button type="button" className="df-btn df-btn-primary" onClick={() => void handleSearch()}>
                    <Search size={14} aria-hidden="true" />
                    <span>搜索</span>
                  </button>
                </div>

                {searchError ? <p className="df-alert df-inline-alert">{searchError}</p> : null}

                {searchResult ? (
                  <div className="df-friend-search-card">
                    <span className="df-friend-ava">
                      {avatarImageSrc(searchResult.avatar) ? (
                        <img src={avatarImageSrc(searchResult.avatar)!} alt={searchResult.nickname} draggable={false} />
                      ) : (
                        searchResult.nickname.slice(0, 1)
                      )}
                    </span>
                    <div className="df-friend-info">
                      <strong>
                        {searchResult.nickname}
                        <em>#{searchResult.friendCode}</em>
                      </strong>
                      <small>
                        LV.{searchResult.level} {searchResult.title}
                      </small>
                    </div>
                    {searchResult.relation === 'friend' ? (
                      <button
                        type="button"
                        className="df-bot-add-btn"
                        onClick={() => {
                          setTab('friends')
                          handleSelectFriend(searchResult)
                        }}
                      >
                        <MessageSquare size={12} aria-hidden="true" />
                        <span>私聊</span>
                      </button>
                    ) : searchResult.relation === 'outgoing_pending' ? (
                      <span className="df-bot-seat-badge">已申请</span>
                    ) : searchResult.relation === 'self' ? (
                      <span className="df-bot-seat-badge">我自己</span>
                    ) : (
                      <button
                        type="button"
                        className="df-btn df-btn-primary df-friend-add-submit"
                        onClick={() => void handleSendRequest(searchResult.userId)}
                      >
                        <UserPlus size={13} aria-hidden="true" />
                        <span>加好友</span>
                      </button>
                    )}
                  </div>
                ) : null}
              </div>
            ) : null}
          </aside>

          {/* Right Pane: Direct Message Chat */}
          <section className="df-friends-chat" aria-label="好友私聊">
            {selectedFriend ? (
              <>
                <div className="df-dm-head">
                  <button
                    type="button"
                    className="df-dm-back-btn"
                    aria-label="返回好友列表"
                    onClick={() => setSelectedFriendId(null)}
                  >
                    <ArrowLeft size={16} />
                  </button>
                  <div className="df-dm-peer">
                    <strong>{selectedFriend.nickname}</strong>
                    <small>
                      {selectedFriend.inGame ? '游戏中' : selectedFriend.online ? '在线' : '离线'} · #{selectedFriend.friendCode}
                    </small>
                  </div>
                </div>

                {actionNotice ? (
                  <p className="df-alert df-inline-alert df-dm-notice" role="status">
                    {actionNotice}
                  </p>
                ) : null}

                <div className="df-dm-messages">
                  {loading && messages.length === 0 ? (
                    <p className="df-friends-empty">加载中…</p>
                  ) : messages.length === 0 ? (
                    <p className="df-friends-empty">和 {selectedFriend.nickname} 打个招呼吧</p>
                  ) : (
                    messages.map((msg) => {
                      const isMe = msg.senderId === authUser.userId
                      const sec = Math.max(1, Math.round((msg.audioDurationMs ?? 1000) / 1000))
                      return (
                        <div key={msg.id} className={`df-dm-row${isMe ? ' is-me' : ''}`}>
                          {msg.msgType === 'room_invite' ? (
                            <div className="df-dm-invite-card">
                              <strong>邀请加入牌局</strong>
                              <small>
                                {msg.ruleSet === 'hongzhong' ? '红中百变' : '经典东风'} · {msg.totalRounds || 8} 局 · 房号{' '}
                                {msg.joinCode || msg.roomCode}
                              </small>
                              <button
                                type="button"
                                className="df-btn df-btn-primary"
                                onClick={() => void handleJoinFromCard(msg)}
                              >
                                一键入座
                              </button>
                            </div>
                          ) : msg.msgType === 'voice' && msg.audioUrl ? (
                            <button
                              type="button"
                              className={`df-dm-bubble is-voice${isMe ? ' is-me' : ''}`}
                              onClick={() => playRecordedVoice(msg.audioUrl!)}
                            >
                              <Volume2 size={14} aria-hidden="true" />
                              <span>{sec}&quot;</span>
                            </button>
                          ) : (
                            <div className={`df-dm-bubble${isMe ? ' is-me' : ''}`}>{msg.content}</div>
                          )}
                          <time className="df-dm-time">{formatMsgTime(msg.createdAt)}</time>
                        </div>
                      )
                    })
                  )}
                  <div ref={msgEndRef} />
                </div>

                <div className="df-dm-composer">
                  <button
                    type="button"
                    className="df-dm-mode-btn"
                    aria-label={voiceInputMode ? '切换文字输入' : '切换按住说话'}
                    onClick={() => setVoiceInputMode((v) => !v)}
                  >
                    {voiceInputMode ? <Keyboard size={16} /> : <Mic size={16} />}
                  </button>

                  {voiceInputMode ? (
                    <div className="df-dm-voice-hold-wrap">
                      <HoldToTalkButton scope="dm" variant="bar" onSent={(clip) => void handleSendVoice(clip)} />
                    </div>
                  ) : (
                    <>
                      <input
                        type="text"
                        value={draft}
                        maxLength={240}
                        placeholder="发送私聊消息…"
                        onChange={(e) => setDraft(e.target.value)}
                        onKeyDown={(e) => {
                          if (e.key === 'Enter' && !e.shiftKey) {
                            e.preventDefault()
                            void handleSendText()
                          }
                        }}
                      />
                      <button
                        type="button"
                        className="df-btn df-btn-primary df-dm-send-btn"
                        disabled={!draft.trim() || sending}
                        onClick={() => void handleSendText()}
                      >
                        <Send size={14} aria-hidden="true" />
                      </button>
                    </>
                  )}
                </div>
              </>
            ) : (
              <div className="df-friends-empty df-dm-placeholder">
                <MessageSquare size={26} aria-hidden="true" />
                <p>选择一位好友开始私聊</p>
              </div>
            )}
          </section>
        </div>
      </div>
    </div>
  )
}
