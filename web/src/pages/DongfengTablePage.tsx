import { useEffect, useMemo, useRef, useState } from 'react'
import { resolveEffectTiming } from '../components/dongfeng/CallEffectOverlay'
import { DongfengTable, type TileFlyer } from '../components/dongfeng/DongfengTable'
import { type ChatBubbleMap } from '../components/dongfeng/TableCloth'
import { createSampleTable, sampleDeck, sampleDraw, sampleHand, sampleSelfDiscards } from '../components/dongfeng/sampleTable'
import type { HandCard } from '../components/dongfeng/types'
import {
  playCallSound,
  playDiscardSound,
  playQuickChatVoice,
  playTileDraw,
  preloadCoreVoices,
  quickPhraseToChatKey,
  setBgmActive,
} from '../lib/sound'
import type { TableChatMessage, TableEffect } from '../types/protocol'

type Flight = TileFlyer & {
  source: 'hand' | 'draw'
  heldDraw: string | null
}

export function DongfengTablePage() {
  const phoneRef = useRef<HTMLDivElement>(null)
  const riverSlotRef = useRef<HTMLDivElement>(null)
  const deckRef = useRef(sampleDeck())
  const locked = useRef(false)
  const [hand, setHand] = useState<HandCard[]>(sampleHand)
  const [draw, setDraw] = useState<HandCard | null>(sampleDraw)
  const [river, setRiver] = useState<string[]>(sampleSelfDiscards)
  const [rightWall, setRightWall] = useState(14)
  const [flyer, setFlyer] = useState<Flight | null>(null)
  const [justDrawn, setJustDrawn] = useState(false)
  const [chatMessages, setChatMessages] = useState<TableChatMessage[]>([])
  const [chatBubbles, setChatBubbles] = useState<ChatBubbleMap>({})
  const [activeEffect, setActiveEffect] = useState<TableEffect | null>(null)
  const bubbleTimerRef = useRef<number | null>(null)
  const effectTimerRef = useRef<number | null>(null)

  useEffect(() => {
    preloadCoreVoices()
    setBgmActive(true)
    return () => {
      setBgmActive(false)
      if (bubbleTimerRef.current !== null) {
        window.clearTimeout(bubbleTimerRef.current)
      }
      if (effectTimerRef.current !== null) {
        window.clearTimeout(effectTimerRef.current)
      }
    }
  }, [])

  const triggerDemoEffect = (effect: TableEffect) => {
    if (effectTimerRef.current !== null) {
      window.clearTimeout(effectTimerRef.current)
    }
    setActiveEffect(effect)
    const { durationMs } = resolveEffectTiming(effect.actorLevel, effect.kind, 'fancy')
    effectTimerRef.current = window.setTimeout(() => {
      setActiveEffect((prev) => (prev?.id === effect.id ? null : prev))
    }, durationMs)
  }

  const handleDemoChat = (text: string, quick = false) => {
    const cleaned = text.trim()
    if (!cleaned) {
      return
    }
    const msg: TableChatMessage = {
      id: `demo-${Date.now()}`,
      roomCode: 'hall',
      seatIndex: 0,
      nickname: '本家',
      text: cleaned,
      quick,
      sentAt: new Date().toISOString(),
    }
    const hasVoice = Boolean(quickPhraseToChatKey(cleaned))
    if (hasVoice) {
      playQuickChatVoice(cleaned)
    }
    setChatMessages((prev) => [...prev.slice(-29), msg])
    setChatBubbles((prev) => ({ ...prev, self: { id: msg.id, text: msg.text, nickname: msg.nickname, hasVoice } }))
    if (bubbleTimerRef.current !== null) {
      window.clearTimeout(bubbleTimerRef.current)
    }
    bubbleTimerRef.current = window.setTimeout(() => {
      setChatBubbles((prev) => {
        if (prev.self?.id !== msg.id) {
          return prev
        }
        const next = { ...prev }
        delete next.self
        return next
      })
    }, 4500)
  }

  const model = useMemo(
    () => createSampleTable({ hand, draw, selfDiscards: river, rightWall }),
    [hand, draw, river, rightWall],
  )

  const reset = () => {
    deckRef.current = sampleDeck()
    locked.current = false
    setHand(sampleHand)
    setDraw(sampleDraw)
    setRiver(sampleSelfDiscards)
    setRightWall(14)
    setFlyer(null)
    setJustDrawn(false)
  }

  const finishFlight = (current: Flight) => {
    setRiver((cards) => [...cards, current.tile])
    if (current.source === 'hand' && current.heldDraw) {
      const joined = current.heldDraw
      setHand((cards) => [...cards, { id: `join-${joined}-${cards.length}`, tile: joined }])
    }
    const nextTile = deckRef.current.shift() ?? '2万'
    setDraw({ id: `draw-${nextTile}-${Date.now()}`, tile: nextTile })
    setRightWall((count) => Math.max(6, count - 1))
    setJustDrawn(true)
    playTileDraw()
    setFlyer(null)
    locked.current = false
    window.setTimeout(() => setJustDrawn(false), 560)
  }

  const launch = (source: 'hand' | 'draw', index: number, element: HTMLElement) => {
    if (locked.current || !phoneRef.current || !riverSlotRef.current) {
      return
    }
    const tile = source === 'draw' ? draw?.tile : hand[index]?.tile
    if (!tile) {
      return
    }
    locked.current = true
    playDiscardSound(tile)
    const phone = phoneRef.current.getBoundingClientRect()
    const from = element.getBoundingClientRect()
    const to = riverSlotRef.current.getBoundingClientRect()
    if (source === 'draw') {
      setDraw(null)
    } else {
      setHand((cards) => cards.filter((_, cardIndex) => cardIndex !== index))
    }
    setFlyer({
      tile,
      x: from.left - phone.left,
      y: from.top - phone.top,
      w: from.width,
      h: from.height,
      tx: to.left - phone.left,
      ty: to.top - phone.top,
      tw: Math.max(22, to.width),
      th: Math.max(32, to.height),
      phase: 'start',
      source,
      heldDraw: source === 'hand' ? (draw?.tile ?? null) : null,
    })
    requestAnimationFrame(() => {
      requestAnimationFrame(() => {
        setFlyer((active) => (active ? { ...active, phase: 'go' } : active))
      })
    })
  }

  return (
    <DongfengTable
      model={model}
      phoneRef={phoneRef}
      discardSlotRef={riverSlotRef}
      dealing={justDrawn}
      flyer={flyer}
      onReset={reset}
      onSelfTile={launch}
      onAction={(index) => {
        if (index === 0) {
          playCallSound('gang')
          triggerDemoEffect({
            id: `demo-gang-${Date.now()}`,
            roomCode: 'hall',
            kind: 'gang',
            subLabel: '明杠',
            actorSeat: 2,
            actorName: '对家',
            actorAvatar: 'avatar-3',
            actorLevel: 9,
            actorTitle: '人形自走挂',
            sourceSeat: 0,
            tile: '9万',
          })
        } else if (index === 1) {
          playCallSound('peng')
          triggerDemoEffect({
            id: `demo-peng-${Date.now()}`,
            roomCode: 'hall',
            kind: 'peng',
            actorSeat: 3,
            actorName: '上家',
            actorAvatar: 'avatar-4',
            actorLevel: 7,
            actorTitle: '牌桌土匪头',
            sourceSeat: 1,
            tile: '5万',
          })
        } else if (index === 2) {
          playCallSound('zimo')
          triggerDemoEffect({
            id: `demo-zimo-${Date.now()}`,
            roomCode: 'hall',
            kind: 'zimo',
            subLabel: '自摸',
            actorSeat: 0,
            actorName: '塞狗雀神',
            actorAvatar: 'avatar-1',
            actorLevel: 10,
            actorTitle: '万物皆可胡',
            tile: '中',
            patternLabel: '碰碰胡',
            multiplier: 2,
          })
        } else if (index === 3) {
          setActiveEffect(null)
        }
      }}
      onFlyerEnd={() => {
        if (flyer) {
          finishFlight(flyer)
        }
      }}
      waits={[
        { tile: '1万', multiplier: 1, reason: '平胡', remaining: 2 },
        { tile: '5万', multiplier: 2, reason: '碰碰胡', remaining: 1 },
      ]}
      hintInitiallyOpen
      chatBubbles={chatBubbles}
      chatMessages={chatMessages}
      onSendChat={handleDemoChat}
      activeEffect={activeEffect}
      selfSeat={0}
      effectSkippable
      onSkipEffect={() => setActiveEffect(null)}
    />
  )
}
