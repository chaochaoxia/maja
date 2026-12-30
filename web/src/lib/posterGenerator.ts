import type { MatchSummary, RuleSet } from '../types/protocol'

export type MatchPosterOptions = {
  summary: MatchSummary
  ruleSet?: RuleSet
  roomCode?: string
  finishedAt?: string
}

function loadImage(src: string): Promise<HTMLImageElement | null> {
  return new Promise((resolve) => {
    const img = new Image()
    img.crossOrigin = 'anonymous'
    img.onload = () => resolve(img)
    img.onerror = () => resolve(null)
    img.src = src
  })
}

function drawRoundedRect(
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  w: number,
  h: number,
  r: number,
) {
  const radius = Math.min(r, w / 2, h / 2)
  ctx.beginPath()
  ctx.moveTo(x + radius, y)
  ctx.arcTo(x + w, y, x + w, y + h, radius)
  ctx.arcTo(x + w, y + h, x, y + h, radius)
  ctx.arcTo(x, y + h, x, y, radius)
  ctx.arcTo(x, y, x + w, y, radius)
  ctx.closePath()
}

function formatPosterDate(iso?: string): string {
  const date = iso ? new Date(iso) : new Date()
  if (Number.isNaN(date.getTime())) {
    return ''
  }
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}.${pad(date.getMonth() + 1)}.${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

function truncateText(ctx: CanvasRenderingContext2D, text: string, maxWidth: number): string {
  if (ctx.measureText(text).width <= maxWidth) {
    return text
  }
  let out = text
  while (out.length > 1 && ctx.measureText(`${out}…`).width > maxWidth) {
    out = out.slice(0, -1)
  }
  return `${out}…`
}

export async function generateMatchPosterDataUrl(options: MatchPosterOptions): Promise<string> {
  const { summary, ruleSet, roomCode, finishedAt } = options
  const rankings = summary.rankings ?? []
  const width = 750
  const cardHeight = 132
  const cardGap = 18
  const listHeight = Math.max(1, rankings.length) * cardHeight + Math.max(0, rankings.length - 1) * cardGap
  const height = Math.max(920, 440 + listHeight + 130)

  const canvas = document.createElement('canvas')
  canvas.width = width
  canvas.height = height
  const ctx = canvas.getContext('2d')
  if (!ctx) {
    throw new Error('当前浏览器不支持生成海报')
  }

  // 1. Deep emerald-jade background gradient
  const bg = ctx.createLinearGradient(0, 0, width, height)
  bg.addColorStop(0, '#042921')
  bg.addColorStop(0.52, '#063329')
  bg.addColorStop(1, '#031c16')
  ctx.fillStyle = bg
  ctx.fillRect(0, 0, width, height)

  // Ambient top radial gold glow
  const glow = ctx.createRadialGradient(width / 2, 130, 10, width / 2, 130, 380)
  glow.addColorStop(0, 'rgba(232, 198, 118, 0.22)')
  glow.addColorStop(1, 'rgba(232, 198, 118, 0)')
  ctx.fillStyle = glow
  ctx.fillRect(0, 0, width, 520)

  // 2. Guofeng double gold border
  ctx.strokeStyle = 'rgba(232, 198, 118, 0.48)'
  ctx.lineWidth = 2.5
  drawRoundedRect(ctx, 26, 26, width - 52, height - 52, 28)
  ctx.stroke()

  ctx.strokeStyle = 'rgba(232, 198, 118, 0.18)'
  ctx.lineWidth = 1.2
  drawRoundedRect(ctx, 38, 38, width - 76, height - 76, 22)
  ctx.stroke()

  // 3. Header brand seal + title
  const brandImg = await loadImage('/brand-icon.png')
  if (brandImg) {
    ctx.save()
    drawRoundedRect(ctx, 64, 68, 76, 76, 20)
    ctx.clip()
    ctx.drawImage(brandImg, 64, 68, 76, 76)
    ctx.restore()
    ctx.strokeStyle = 'rgba(232, 198, 118, 0.55)'
    ctx.lineWidth = 2
    drawRoundedRect(ctx, 64, 68, 76, 76, 20)
    ctx.stroke()
  }

  const titleX = brandImg ? 160 : 68
  ctx.fillStyle = '#f6df9d'
  ctx.font = '700 40px "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif'
  ctx.fillText('塞狗红中 · 战绩单', titleX, 108)

  const ruleText = ruleSet === 'classic' ? '经典东风' : ruleSet === 'hongzhong' ? '红中百变' : '熟人牌局'
  const roundsText =
    summary.completedRounds && summary.totalRounds
      ? `${summary.completedRounds}/${summary.totalRounds}局`
      : summary.totalRounds
        ? `${summary.totalRounds}局`
        : '整场战绩'
  const metaParts = [ruleText, roundsText]
  if (roomCode) metaParts.push(`房号 ${roomCode}`)
  const dateText = formatPosterDate(finishedAt)
  if (dateText) metaParts.push(dateText)

  ctx.fillStyle = 'rgba(218, 236, 227, 0.78)'
  ctx.font = '500 21px "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif'
  ctx.fillText(metaParts.join(' · '), titleX, 144)

  // Divider line
  const dividerGrad = ctx.createLinearGradient(64, 0, width - 64, 0)
  dividerGrad.addColorStop(0, 'rgba(232, 198, 118, 0)')
  dividerGrad.addColorStop(0.5, 'rgba(232, 198, 118, 0.55)')
  dividerGrad.addColorStop(1, 'rgba(232, 198, 118, 0)')
  ctx.fillStyle = dividerGrad
  ctx.fillRect(64, 174, width - 128, 2)

  // 4. Award highlight strip (Champion / Charity / Win King)
  const champion = rankings[0]
  const topPao = [...rankings].sort((a, b) => b.discardLossCount - a.discardLossCount)[0]
  const topHu = [...rankings].sort((a, b) => b.huCount - a.huCount)[0]

  const awards: Array<{ label: string; value: string; accent: string }> = [
    {
      label: '👑 大赢家',
      value: champion ? champion.nickname : '-',
      accent: '#f6df9d',
    },
    {
      label: '🔥 点炮慈善家',
      value: topPao && topPao.discardLossCount > 0 ? `${topPao.nickname} (${topPao.discardLossCount})` : '本场无慈善',
      accent: '#ff9d8d',
    },
    {
      label: '🀄 胡牌王',
      value: topHu && topHu.huCount > 0 ? `${topHu.nickname} (${topHu.huCount}胡)` : '-',
      accent: '#8ef0c9',
    },
  ]

  const awardW = (width - 128 - 24) / 3
  awards.forEach((award, idx) => {
    const ax = 64 + idx * (awardW + 12)
    const ay = 200
    drawRoundedRect(ctx, ax, ay, awardW, 92, 16)
    ctx.fillStyle = 'rgba(255, 255, 255, 0.045)'
    ctx.fill()
    ctx.strokeStyle = 'rgba(232, 198, 118, 0.24)'
    ctx.lineWidth = 1.2
    ctx.stroke()

    ctx.fillStyle = 'rgba(218, 236, 227, 0.72)'
    ctx.font = '600 19px "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif'
    ctx.fillText(award.label, ax + 16, ay + 34)

    ctx.fillStyle = award.accent
    ctx.font = '700 22px "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif'
    ctx.fillText(truncateText(ctx, award.value, awardW - 32), ax + 16, ay + 70)
  })

  // 5. Ranking cards
  let cursorY = 322
  rankings.forEach((item, idx) => {
    const isChamp = item.rank === 1
    drawRoundedRect(ctx, 64, cursorY, width - 128, cardHeight, 20)
    if (isChamp) {
      const cardGrad = ctx.createLinearGradient(64, cursorY, width - 64, cursorY + cardHeight)
      cardGrad.addColorStop(0, 'rgba(232, 198, 118, 0.22)')
      cardGrad.addColorStop(1, 'rgba(176, 128, 42, 0.1)')
      ctx.fillStyle = cardGrad
      ctx.fill()
      ctx.strokeStyle = 'rgba(246, 223, 157, 0.68)'
      ctx.lineWidth = 2
      ctx.stroke()
    } else {
      ctx.fillStyle = 'rgba(255, 255, 255, 0.04)'
      ctx.fill()
      ctx.strokeStyle = 'rgba(232, 198, 118, 0.2)'
      ctx.lineWidth = 1.2
      ctx.stroke()
    }

    // Rank badge circle
    const badgeCx = 114
    const badgeCy = cursorY + cardHeight / 2
    ctx.beginPath()
    ctx.arc(badgeCx, badgeCy, 26, 0, Math.PI * 2)
    ctx.fillStyle = isChamp ? '#e6c265' : idx === 1 ? 'rgba(196, 212, 220, 0.22)' : 'rgba(255, 255, 255, 0.1)'
    ctx.fill()

    ctx.fillStyle = isChamp ? '#1b1406' : '#e8f4ee'
    ctx.font = '800 26px "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif'
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillText(String(item.rank), badgeCx, badgeCy + 1)

    // Nickname
    ctx.textAlign = 'left'
    ctx.textBaseline = 'alphabetic'
    ctx.fillStyle = isChamp ? '#fff2c4' : '#f1f8f4'
    ctx.font = '700 30px "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif'
    ctx.fillText(truncateText(ctx, item.nickname, 310), 160, cursorY + 56)

    // Sub-stats line
    ctx.fillStyle = 'rgba(206, 229, 218, 0.78)'
    ctx.font = '500 20px "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif'
    ctx.fillText(
      `胡牌 ${item.huCount}   ·   点炮 ${item.discardLossCount}   ·   胜局 ${item.winRounds}`,
      160,
      cursorY + 98,
    )

    // Score on the right
    const scoreStr = item.score > 0 ? `+${item.score}` : String(item.score)
    ctx.textAlign = 'right'
    ctx.fillStyle = item.score > 0 ? '#f6df9d' : item.score < 0 ? '#ff8b78' : '#d8e6df'
    ctx.font = '800 42px "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif'
    ctx.fillText(scoreStr, width - 92, cursorY + 78)
    ctx.textAlign = 'left'

    cursorY += cardHeight + cardGap
  })

  // 6. Footer stamp
  const footerY = height - 68
  ctx.fillStyle = 'rgba(232, 198, 118, 0.65)'
  ctx.font = '600 20px "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif'
  ctx.textAlign = 'center'
  ctx.fillText('Maja · 塞狗红中   |   牌桌见真章，群里见分晓', width / 2, footerY)
  ctx.textAlign = 'left'

  return canvas.toDataURL('image/png')
}

export function isIOSDevice(): boolean {
  if (typeof navigator === 'undefined') {
    return false
  }
  const ua = navigator.userAgent || ''
  return /iPad|iPhone|iPod/i.test(ua) || (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1)
}

export function dataUrlToBlob(dataUrl: string): Blob {
  const [header, base64] = dataUrl.split(',')
  const mimeMatch = /data:([^;]+);/i.exec(header || '')
  const mime = mimeMatch?.[1] || 'image/png'
  const binary = atob(base64 || '')
  const bytes = new Uint8Array(binary.length)
  for (let i = 0; i < binary.length; i += 1) {
    bytes[i] = binary.charCodeAt(i)
  }
  return new Blob([bytes], { type: mime })
}

export async function savePosterDataUrl(dataUrl: string, filename: string): Promise<'shared' | 'downloaded' | 'longpress'> {
  const blob = dataUrlToBlob(dataUrl)

  // iOS Safari / PWA blocks <a download> on PNG data URLs; use native Share Sheet ("Save Image") or long-press fallback.
  if (isIOSDevice()) {
    if (typeof navigator !== 'undefined' && typeof navigator.share === 'function' && typeof File !== 'undefined') {
      try {
        const file = new File([blob], filename, { type: 'image/png' })
        if (typeof navigator.canShare !== 'function' || navigator.canShare({ files: [file] })) {
          await navigator.share({ title: '塞狗红中 · 战绩单', files: [file] })
          return 'shared'
        }
      } catch (err) {
        // User canceled share sheet -> treat as handled; otherwise fall through to long-press hint
        if (err instanceof DOMException && err.name === 'AbortError') {
          return 'shared'
        }
      }
    }
    return 'longpress'
  }

  const blobUrl = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = blobUrl
  link.download = filename
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  window.setTimeout(() => URL.revokeObjectURL(blobUrl), 5000)
  return 'downloaded'
}

export function downloadPosterDataUrl(dataUrl: string, filename: string) {
  void savePosterDataUrl(dataUrl, filename)
}

export async function canSharePosterFile(): Promise<boolean> {
  if (typeof navigator === 'undefined' || typeof navigator.share !== 'function' || typeof File === 'undefined') {
    return false
  }
  try {
    const probe = new File([new Uint8Array([0])], 'probe.png', { type: 'image/png' })
    return typeof navigator.canShare === 'function' ? navigator.canShare({ files: [probe] }) : false
  } catch {
    return false
  }
}

export async function sharePosterDataUrl(dataUrl: string, filename: string): Promise<void> {
  const blob = dataUrlToBlob(dataUrl)
  const file = new File([blob], filename, { type: 'image/png' })
  await navigator.share({
    title: '塞狗红中 · 战绩单',
    files: [file],
  })
}
