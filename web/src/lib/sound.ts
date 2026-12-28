import { resolveApiUrl } from './server'

export type VoicePack = 'mandarin' | 'cantonese' | 'teochew' | 'off'
export type BgmTrack = 'feast' | 'war-drum' | 'night-market' | 'off'

export type SoundConfig = {
  enabled: boolean
  voicePack: VoicePack
  volume: number
}

export type BgmConfig = {
  enabled: boolean
  track: BgmTrack
  volume: number
}

export type CallSoundKind = 'peng' | 'gang' | 'dianpao' | 'zimo'

export const VOICE_PACK_OPTIONS: Array<{
  id: VoicePack
  name: string
  desc: string
}> = [
  { id: 'mandarin', name: '普通话', desc: '标准播报' },
  { id: 'teochew', name: '潮汕话', desc: '汕头口音' },
  { id: 'cantonese', name: '粤语', desc: '港式粤语' },
  { id: 'off', name: '仅音效', desc: '无人声' },
]

export const BGM_TRACK_OPTIONS: Array<{
  id: BgmTrack
  name: string
  desc: string
}> = [
  { id: 'feast', name: '塞狗夜宴', desc: '国潮默认' },
  { id: 'war-drum', name: '红中战鼓', desc: '热血战鼓' },
  { id: 'night-market', name: '夜市搓麻', desc: '潮酷节拍' },
  { id: 'off', name: '关闭音乐', desc: '静音' },
]

const TILE_KEY_MAP: Record<string, string> = {
  '1万': '1m',
  '2万': '2m',
  '3万': '3m',
  '4万': '4m',
  '5万': '5m',
  '6万': '6m',
  '7万': '7m',
  '8万': '8m',
  '9万': '9m',
  '1W': '1m',
  '2W': '2m',
  '3W': '3m',
  '4W': '4m',
  '5W': '5m',
  '6W': '6m',
  '7W': '7m',
  '8W': '8m',
  '9W': '9m',
  '1筒': '1p',
  '2筒': '2p',
  '3筒': '3p',
  '4筒': '4p',
  '5筒': '5p',
  '6筒': '6p',
  '7筒': '7p',
  '8筒': '8p',
  '9筒': '9p',
  '1B': '1p',
  '2B': '2p',
  '3B': '3p',
  '4B': '4p',
  '5B': '5p',
  '6B': '6p',
  '7B': '7p',
  '8B': '8p',
  '9B': '9p',
  '1条': '1s',
  '2条': '2s',
  '3条': '3s',
  '4条': '4s',
  '5条': '5s',
  '6条': '6s',
  '7条': '7s',
  '8条': '8s',
  '9条': '9s',
  '1T': '1s',
  '2T': '2s',
  '3T': '3s',
  '4T': '4s',
  '5T': '5s',
  '6T': '6s',
  '7T': '7s',
  '8T': '8s',
  '9T': '9s',
  东: '1z',
  东风: '1z',
  EAST: '1z',
  南: '2z',
  南风: '2z',
  SOUTH: '2z',
  西: '3z',
  西风: '3z',
  WEST: '3z',
  北: '4z',
  北风: '4z',
  NORTH: '4z',
  白: '5z',
  白板: '5z',
  BAI: '5z',
  发: '6z',
  发财: '6z',
  FA: '6z',
  中: '7z',
  红中: '7z',
  ZHONG: '7z',
}

export function tileToAudioKey(tile: string): string | null {
  const trimmed = tile.trim()
  if (!trimmed) {
    return null
  }
  return TILE_KEY_MAP[trimmed] ?? TILE_KEY_MAP[trimmed.toUpperCase()] ?? null
}

const QUICK_CHAT_KEY_MAP: Record<string, string> = {
  '碰什么碰！': 'q1',
  '碰走我的亮牌了！': 'q2',
  '快点吧，我等到花儿都谢了': 'q3',
  '这牌怎么打啊，手气太背了': 'q4',
  '各位手下留情，别点炮啊': 'q5',
  '听牌了，小心放炮！': 'q6',
  '别杠了，给条活路吧': 'q7',
  '自摸一把，今晚加菜！': 'q8',
  '好牌！这波稳了': 'q9',
  '承让承让，再来一局': 'q10',
}

export function quickPhraseToChatKey(text: string): string | null {
  const trimmed = text.trim()
  if (!trimmed) {
    return null
  }
  return QUICK_CHAT_KEY_MAP[trimmed] ?? null
}

let config: SoundConfig = {
  enabled: true,
  voicePack: 'mandarin',
  volume: 0.85,
}

let bgmConfig: BgmConfig = {
  enabled: true,
  track: 'feast',
  volume: 0.32,
}

let audioCtx: AudioContext | null = null
let unlockBound = false
let hardwareUnlocked = false
let activeVoiceSource: AudioBufferSourceNode | null = null
let activeHtmlAudio: HTMLAudioElement | null = null
let unlockedVoiceAudio: HTMLAudioElement | null = null
let pendingVoiceTimer: number | null = null
let voiceSequence = 0

// 44-byte minimal silent PCM WAV used to unlock HTMLAudioElement on first user gesture (iOS/Safari/WebView)
const SILENT_WAV_DATA_URI =
  'data:audio/wav;base64,UklGRigAAABXQVZFZm10IBIAAAABAAEARKwAAIhYAQACABAAAABkYXRhAgAAAAEA'

const ALL_TILE_CLIP_KEYS: readonly string[] = [
  '1m', '2m', '3m', '4m', '5m', '6m', '7m', '8m', '9m',
  '1p', '2p', '3p', '4p', '5p', '6p', '7p', '8p', '9p',
  '1s', '2s', '3s', '4s', '5s', '6s', '7s', '8s', '9s',
  '1z', '2z', '3z', '4z', '5z', '6z', '7z',
]
const CORE_CALL_CLIP_KEYS: readonly string[] = ['peng', 'gang', 'hu', 'zimo', 'ting']
const preloadedPacks = new Set<string>()

let bgmSceneActive = false
let bgmPreviewActive = false
let bgmSource: AudioBufferSourceNode | null = null
let bgmGainNode: GainNode | null = null
let bgmHtmlAudio: HTMLAudioElement | null = null
let bgmPlayingTrack: Exclude<BgmTrack, 'off'> | null = null
let bgmLoadSequence = 0
let bgmDuckMultiplier = 1
let bgmDuckRestoreTimer: number | null = null
let bgmDuckGeneration = 0
let bgmHtmlFadeTimer: number | null = null

const decodedCache = new Map<string, AudioBuffer>()
const pendingLoads = new Map<string, Promise<AudioBuffer | null>>()

type WebkitWindow = Window & {
  webkitAudioContext?: typeof AudioContext
}

type AudioSessionNavigator = Navigator & {
  audioSession?: {
    type?: string
  }
}

function isIosDevice(): boolean {
  if (typeof navigator === 'undefined') {
    return false
  }
  const ua = navigator.userAgent || ''
  if (/iPhone|iPad|iPod/i.test(ua)) {
    return true
  }
  // iPadOS 13+ Safari reports Macintosh with multi-touch support
  return /Macintosh/i.test(ua) && typeof navigator.maxTouchPoints === 'number' && navigator.maxTouchPoints > 1
}

function configureIosAmbientAudioSession() {
  if (typeof navigator === 'undefined') {
    return
  }
  try {
    const nav = navigator as AudioSessionNavigator
    if (nav.audioSession && nav.audioSession.type !== 'ambient') {
      // 显式声明 ambient 会话，确保 iOS 严格遵循手机侧边静音开关
      nav.audioSession.type = 'ambient'
    }
  } catch {
    // ignore unsupported audioSession
  }
}

function isContextInterrupted(ctx: AudioContext): boolean {
  return (ctx.state as string) === 'interrupted'
}

function recreateAudioContext(): AudioContext | null {
  if (typeof window === 'undefined') {
    return null
  }
  stopBgmNodes()
  if (audioCtx) {
    try {
      void Promise.resolve(audioCtx.close()).catch(() => {})
    } catch {
      // ignore
    }
    audioCtx = null
  }
  hardwareUnlocked = false
  pendingLoads.clear()
  return getAudioContext()
}

function getAudioContext(): AudioContext | null {
  if (typeof window === 'undefined') {
    return null
  }
  configureIosAmbientAudioSession()
  if (audioCtx) {
    if (audioCtx.state === 'closed') {
      audioCtx = null
    } else {
      return audioCtx
    }
  }
  const Ctor = window.AudioContext ?? (window as WebkitWindow).webkitAudioContext
  if (!Ctor) {
    return null
  }
  try {
    audioCtx = new Ctor()
    return audioCtx
  } catch {
    return null
  }
}

function isContextRunning(ctx: AudioContext): boolean {
  return ctx.state === 'running'
}

function playSilentUnlockBuffer(ctx: AudioContext) {
  try {
    const buffer = ctx.createBuffer(1, 1, 22050)
    const src = ctx.createBufferSource()
    src.buffer = buffer
    src.connect(ctx.destination)
    src.start(0)
  } catch {
    // ignore in minimal mock contexts
  }
}

function unlockReusableHtmlAudio() {
  // iOS 上播放任何 HTML <audio>（哪怕静音 WAV）都会把 Safari 音频会话强切到 playback，导致无视物理静音键；
  // 因此 iOS 端只使用 Web Audio API，不初始化 HTMLAudio。
  if (isIosDevice() || unlockedVoiceAudio || typeof Audio === 'undefined' || isJsdomEnv()) {
    return
  }
  try {
    const el = new Audio(SILENT_WAV_DATA_URI)
    el.preload = 'auto'
    el.volume = 0
    unlockedVoiceAudio = el
    void Promise.resolve(el.play())
      .then(() => {
        try {
          el.pause()
          el.currentTime = 0
        } catch {
          // ignore
        }
      })
      .catch(() => {
        // will retry on next gesture
        unlockedVoiceAudio = null
      })
  } catch {
    unlockedVoiceAudio = null
  }
}

export function bindAudioUnlock() {
  if (unlockBound || typeof window === 'undefined') {
    return
  }
  unlockBound = true
  const unlock = () => {
    configureIosAmbientAudioSession()
    let ctx = getAudioContext()
    if (ctx && isContextInterrupted(ctx)) {
      // iOS 切后台/来电/锁屏后 AudioContext 进入 interrupted 状态，直接重建避免卡死无声
      ctx = recreateAudioContext()
    }
    if (ctx) {
      if (!isContextRunning(ctx)) {
        const targetCtx = ctx
        let settled = false
        const stallGuard = window.setTimeout(() => {
          if (settled || audioCtx !== targetCtx || isContextRunning(targetCtx)) {
            return
          }
          // 若 resume 卡死超过 400ms 仍未 running，重建 AudioContext 防止必须重启页面
          const fresh = recreateAudioContext()
          if (fresh) {
            void Promise.resolve(fresh.resume())
              .then(() => {
                if (isContextRunning(fresh)) {
                  hardwareUnlocked = true
                  playSilentUnlockBuffer(fresh)
                  syncBgmPlayback()
                }
              })
              .catch(() => {})
          }
        }, 400)
        void Promise.resolve(targetCtx.resume())
          .then(() => {
            settled = true
            window.clearTimeout(stallGuard)
            if (!hardwareUnlocked && isContextRunning(targetCtx)) {
              hardwareUnlocked = true
              playSilentUnlockBuffer(targetCtx)
            }
            syncBgmPlayback()
          })
          .catch(() => {
            settled = true
            window.clearTimeout(stallGuard)
          })
      } else if (!hardwareUnlocked) {
        hardwareUnlocked = true
        playSilentUnlockBuffer(ctx)
        syncBgmPlayback()
      } else {
        syncBgmPlayback()
      }
    } else {
      syncBgmPlayback()
    }
    unlockReusableHtmlAudio()
  }
  const recoverOnForeground = () => {
    if (typeof document !== 'undefined' && document.visibilityState === 'hidden') {
      syncBgmPlayback()
      return
    }
    configureIosAmbientAudioSession()
    const ctx = audioCtx
    if (ctx && isContextInterrupted(ctx)) {
      const fresh = recreateAudioContext()
      if (fresh) {
        void Promise.resolve(fresh.resume())
          .then(() => syncBgmPlayback())
          .catch(() => {})
      }
      return
    }
    if (ctx && !isContextRunning(ctx) && ctx.state !== 'closed') {
      void Promise.resolve(ctx.resume())
        .then(() => syncBgmPlayback())
        .catch(() => {})
    } else {
      syncBgmPlayback()
    }
  }
  window.addEventListener('pointerdown', unlock, { passive: true })
  window.addEventListener('touchstart', unlock, { passive: true })
  window.addEventListener('touchend', unlock, { passive: true })
  window.addEventListener('click', unlock, { passive: true })
  window.addEventListener('keydown', unlock, { passive: true })
  window.addEventListener('pageshow', recoverOnForeground, { passive: true })
  window.addEventListener('focus', recoverOnForeground, { passive: true })
  if (typeof document !== 'undefined') {
    document.addEventListener('visibilitychange', recoverOnForeground)
  }
}

export function setSoundConfig(next: SoundConfig) {
  const prevPack = config.voicePack
  config = {
    enabled: Boolean(next.enabled),
    voicePack: next.voicePack,
    volume: Math.max(0, Math.min(1, Number.isFinite(next.volume) ? next.volume : 0.85)),
  }
  if (!config.enabled) {
    stopActiveVoice()
  } else if (config.voicePack !== 'off' && config.voicePack !== prevPack) {
    preloadCoreVoices(config.voicePack)
  }
}

export function getSoundConfig(): SoundConfig {
  return { ...config }
}

export function setBgmConfig(next: BgmConfig) {
  bgmConfig = {
    enabled: Boolean(next.enabled),
    track: next.track,
    volume: Math.max(0, Math.min(1, Number.isFinite(next.volume) ? next.volume : 0.32)),
  }
  syncBgmPlayback()
}

export function getBgmConfig(): BgmConfig {
  return { ...bgmConfig }
}

export function setBgmActive(active: boolean) {
  bgmSceneActive = active
  syncBgmPlayback()
}

export function setBgmPreviewActive(active: boolean) {
  bgmPreviewActive = active
  syncBgmPlayback()
}

function bgmUrl(track: Exclude<BgmTrack, 'off'>): string {
  return `/audio/bgm/${track}.m4a`
}

function targetBgmGain(): number {
  if (!bgmConfig.enabled || bgmConfig.track === 'off') {
    return 0
  }
  return Math.max(0, Math.min(1, bgmConfig.volume * bgmDuckMultiplier))
}

function applyBgmGain(smooth = true, timeConstantSec = 0.08) {
  const level = targetBgmGain()
  if (bgmGainNode && audioCtx) {
    try {
      if (smooth) {
        bgmGainNode.gain.setTargetAtTime(level, audioCtx.currentTime, timeConstantSec)
      } else {
        bgmGainNode.gain.setValueAtTime(level, audioCtx.currentTime)
      }
    } catch {
      // ignore Web Audio state errors
    }
  }
  if (bgmHtmlAudio) {
    if (bgmHtmlFadeTimer !== null && typeof window !== 'undefined') {
      window.clearInterval(bgmHtmlFadeTimer)
      bgmHtmlFadeTimer = null
    }
    try {
      if (!smooth || typeof window === 'undefined') {
        bgmHtmlAudio.volume = level
      } else {
        const audio = bgmHtmlAudio
        const startVol = audio.volume
        const delta = level - startVol
        if (Math.abs(delta) < 0.01) {
          audio.volume = level
        } else {
          const steps = 6
          let step = 0
          const stepMs = Math.max(18, Math.round((timeConstantSec * 1000) / steps))
          bgmHtmlFadeTimer = window.setInterval(() => {
            step += 1
            if (!bgmHtmlAudio || bgmHtmlAudio !== audio || step >= steps) {
              if (bgmHtmlAudio === audio) {
                try {
                  audio.volume = level
                } catch {
                  // ignore
                }
              }
              if (bgmHtmlFadeTimer !== null) {
                window.clearInterval(bgmHtmlFadeTimer)
                bgmHtmlFadeTimer = null
              }
              return
            }
            try {
              audio.volume = Math.max(0, Math.min(1, startVol + (delta * step) / steps))
            } catch {
              // ignore
            }
          }, stepMs)
        }
      }
    } catch {
      // ignore
    }
  }
}

function stopBgmNodes() {
  bgmLoadSequence += 1
  if (bgmSource) {
    try {
      bgmSource.stop()
      bgmSource.disconnect()
    } catch {
      // ignore
    }
    bgmSource = null
  }
  if (bgmGainNode) {
    try {
      bgmGainNode.disconnect()
    } catch {
      // ignore
    }
    bgmGainNode = null
  }
  if (bgmHtmlAudio) {
    try {
      bgmHtmlAudio.pause()
      bgmHtmlAudio.currentTime = 0
    } catch {
      // ignore
    }
    bgmHtmlAudio = null
  }
  bgmPlayingTrack = null
}

function shouldRunBgm(): boolean {
  if (typeof window === 'undefined') {
    return false
  }
  if (typeof document !== 'undefined' && document.visibilityState === 'hidden') {
    return false
  }
  return (bgmSceneActive || bgmPreviewActive) && bgmConfig.enabled && bgmConfig.track !== 'off' && bgmConfig.volume > 0.001
}

function syncBgmPlayback() {
  if (!shouldRunBgm()) {
    stopBgmNodes()
    return
  }
  const desired = bgmConfig.track as Exclude<BgmTrack, 'off'>
  if (bgmPlayingTrack === desired && (bgmSource || bgmHtmlAudio)) {
    applyBgmGain(true)
    if (bgmHtmlAudio && bgmHtmlAudio.paused) {
      try {
        void Promise.resolve(bgmHtmlAudio.play()).catch(() => {})
      } catch {
        // ignore in jsdom / autoplay-blocked environments
      }
    }
    return
  }
  stopBgmNodes()
  bindAudioUnlock()
  const seq = bgmLoadSequence
  const url = bgmUrl(desired)
  const ctx = getAudioContext()
  if (ctx && typeof ctx.decodeAudioData === 'function') {
    if (!isContextRunning(ctx)) {
      void Promise.resolve(ctx.resume()).catch(() => {})
    }
    void loadVoiceBuffer(ctx, url).then((buffer) => {
      if (seq !== bgmLoadSequence || !shouldRunBgm() || bgmConfig.track !== desired) {
        return
      }
      if (!buffer) {
        startBgmHtmlFallback(desired, url, seq)
        return
      }
      const startBgmNode = (runningCtx: AudioContext) => {
        if (seq !== bgmLoadSequence || !shouldRunBgm() || bgmConfig.track !== desired) {
          return
        }
        try {
          const src = runningCtx.createBufferSource()
          src.buffer = buffer
          src.loop = true
          const gain = runningCtx.createGain()
          gain.gain.setValueAtTime(0.001, runningCtx.currentTime)
          gain.gain.setTargetAtTime(targetBgmGain(), runningCtx.currentTime, 0.14)
          src.connect(gain)
          gain.connect(runningCtx.destination)
          bgmSource = src
          bgmGainNode = gain
          bgmPlayingTrack = desired
          src.start(0)
        } catch {
          startBgmHtmlFallback(desired, url, seq)
        }
      }
      if (isContextRunning(ctx)) {
        startBgmNode(ctx)
      } else {
        void Promise.resolve(ctx.resume())
          .then(() => {
            if (isContextRunning(ctx)) {
              startBgmNode(ctx)
            }
          })
          .catch(() => {})
      }
    })
    return
  }
  startBgmHtmlFallback(desired, url, seq)
}

function isJsdomEnv(): boolean {
  return typeof navigator !== 'undefined' && /jsdom/i.test(navigator.userAgent)
}

function startBgmHtmlFallback(track: Exclude<BgmTrack, 'off'>, url: string, seq: number) {
  // iOS 禁止回落到 HTMLAudio 播放 BGM，否则会绕过手机物理静音开关
  if (isIosDevice() || typeof Audio === 'undefined' || isJsdomEnv() || seq !== bgmLoadSequence || !shouldRunBgm()) {
    return
  }
  try {
    const audio = new Audio(url)
    audio.loop = true
    audio.volume = targetBgmGain()
    bgmHtmlAudio = audio
    bgmPlayingTrack = track
    void Promise.resolve(audio.play()).catch(() => {})
  } catch {
    // ignore in non-media environments
  }
}

function duckBgmForVoice(holdMs = 1400) {
  if (!shouldRunBgm()) {
    return
  }
  bgmDuckGeneration += 1
  const gen = bgmDuckGeneration
  if (bgmDuckRestoreTimer !== null && typeof window !== 'undefined') {
    window.clearTimeout(bgmDuckRestoreTimer)
    bgmDuckRestoreTimer = null
  }
  bgmDuckMultiplier = 0.28
  // 快压（45ms）：人声立刻清晰突出
  applyBgmGain(true, 0.045)
  if (typeof window !== 'undefined') {
    bgmDuckRestoreTimer = window.setTimeout(() => {
      if (gen !== bgmDuckGeneration) {
        return
      }
      bgmDuckRestoreTimer = null
      bgmDuckMultiplier = 1
      // 慢回（240ms）：人声结束后 BGM 柔和回弹
      applyBgmGain(true, 0.24)
    }, holdMs)
  }
}

function scheduleBgmDuckRestore(delayMs: number, expectedVoiceSeq: number) {
  if (!shouldRunBgm() || bgmDuckMultiplier >= 0.99 || expectedVoiceSeq !== voiceSequence) {
    return
  }
  const gen = bgmDuckGeneration
  if (bgmDuckRestoreTimer !== null && typeof window !== 'undefined') {
    window.clearTimeout(bgmDuckRestoreTimer)
    bgmDuckRestoreTimer = null
  }
  if (typeof window !== 'undefined') {
    bgmDuckRestoreTimer = window.setTimeout(() => {
      if (gen !== bgmDuckGeneration || expectedVoiceSeq !== voiceSequence) {
        return
      }
      bgmDuckRestoreTimer = null
      bgmDuckMultiplier = 1
      applyBgmGain(true, 0.24)
    }, Math.max(80, Math.round(delayMs)))
  }
}

function effectiveVolume(multiplier = 1): number {
  if (!config.enabled || config.volume <= 0.001) {
    return 0
  }
  return Math.max(0, Math.min(1, config.volume * multiplier))
}

function ensureRunningContext(): AudioContext | null {
  if (!config.enabled || config.volume <= 0.001) {
    return null
  }
  bindAudioUnlock()
  const ctx = getAudioContext()
  if (!ctx) {
    return null
  }
  if (!isContextRunning(ctx)) {
    void Promise.resolve(ctx.resume()).catch(() => {})
  }
  return ctx
}

function runWithRunningContext(fn: (ctx: AudioContext) => void) {
  const ctx = ensureRunningContext()
  if (!ctx) {
    return
  }
  if (isContextRunning(ctx)) {
    fn(ctx)
    return
  }
  void Promise.resolve(ctx.resume())
    .then(() => {
      if (isContextRunning(ctx) && config.enabled && config.volume > 0.001) {
        fn(ctx)
      }
    })
    .catch(() => {})
}

function createNoiseBuffer(ctx: AudioContext, durationSec: number): AudioBuffer {
  const length = Math.max(1, Math.floor(ctx.sampleRate * durationSec))
  const buffer = ctx.createBuffer(1, length, ctx.sampleRate)
  const data = buffer.getChannelData(0)
  for (let i = 0; i < length; i += 1) {
    data[i] = Math.random() * 2 - 1
  }
  return buffer
}

function scheduleTone(
  ctx: AudioContext,
  opts: {
    freq: number
    endFreq?: number
    type?: OscillatorType
    start: number
    duration: number
    gain: number
    attack?: number
  },
) {
  const osc = ctx.createOscillator()
  const amp = ctx.createGain()
  osc.type = opts.type ?? 'sine'
  osc.frequency.setValueAtTime(opts.freq, opts.start)
  if (opts.endFreq !== undefined) {
    osc.frequency.exponentialRampToValueAtTime(Math.max(20, opts.endFreq), opts.start + opts.duration)
  }
  const attack = opts.attack ?? 0.004
  amp.gain.setValueAtTime(0.0001, opts.start)
  amp.gain.linearRampToValueAtTime(Math.max(0.0002, opts.gain), opts.start + attack)
  amp.gain.exponentialRampToValueAtTime(0.0001, opts.start + opts.duration)
  osc.connect(amp)
  amp.connect(ctx.destination)
  osc.start(opts.start)
  osc.stop(opts.start + opts.duration + 0.01)
}

function scheduleNoiseBurst(
  ctx: AudioContext,
  opts: {
    start: number
    duration: number
    gain: number
    filterType: BiquadFilterType
    freq: number
    q?: number
  },
) {
  const source = ctx.createBufferSource()
  source.buffer = createNoiseBuffer(ctx, opts.duration)
  const filter = ctx.createBiquadFilter()
  filter.type = opts.filterType
  filter.frequency.setValueAtTime(opts.freq, opts.start)
  if (opts.q !== undefined) {
    filter.Q.setValueAtTime(opts.q, opts.start)
  }
  const amp = ctx.createGain()
  amp.gain.setValueAtTime(0.0001, opts.start)
  amp.gain.linearRampToValueAtTime(Math.max(0.0002, opts.gain), opts.start + 0.003)
  amp.gain.exponentialRampToValueAtTime(0.0001, opts.start + opts.duration)
  source.connect(filter)
  filter.connect(amp)
  amp.connect(ctx.destination)
  source.start(opts.start)
  source.stop(opts.start + opts.duration + 0.01)
}

function scheduleClack(ctx: AudioContext, at: number, vol: number, pitchScale = 1) {
  // Woody table body + crisp ivory tile snap
  scheduleTone(ctx, {
    freq: 240 * pitchScale,
    endFreq: 95 * pitchScale,
    type: 'triangle',
    start: at,
    duration: 0.065,
    gain: vol * 0.42,
    attack: 0.002,
  })
  scheduleTone(ctx, {
    freq: 1920 * pitchScale,
    endFreq: 1120 * pitchScale,
    type: 'sine',
    start: at,
    duration: 0.028,
    gain: vol * 0.22,
    attack: 0.001,
  })
  scheduleNoiseBurst(ctx, {
    start: at,
    duration: 0.042,
    gain: vol * 0.36,
    filterType: 'bandpass',
    freq: 2600 * pitchScale,
    q: 1.8,
  })
}

export function playTileSelect() {
  const vol = effectiveVolume(0.45)
  if (vol <= 0) {
    return
  }
  runWithRunningContext((ctx) => {
    const now = ctx.currentTime
    scheduleTone(ctx, {
      freq: 1680,
      endFreq: 1180,
      type: 'sine',
      start: now,
      duration: 0.032,
      gain: vol * 0.26,
      attack: 0.0015,
    })
    scheduleNoiseBurst(ctx, {
      start: now,
      duration: 0.018,
      gain: vol * 0.18,
      filterType: 'highpass',
      freq: 2800,
    })
  })
}

export function playTileDraw() {
  const vol = effectiveVolume(0.42)
  if (vol <= 0) {
    return
  }
  runWithRunningContext((ctx) => {
    const now = ctx.currentTime
    scheduleNoiseBurst(ctx, {
      start: now,
      duration: 0.068,
      gain: vol * 0.2,
      filterType: 'bandpass',
      freq: 1550,
      q: 1.4,
    })
    scheduleTone(ctx, {
      freq: 620,
      endFreq: 860,
      type: 'sine',
      start: now + 0.01,
      duration: 0.045,
      gain: vol * 0.1,
    })
  })
}

export function playTileDiscard() {
  const vol = effectiveVolume(0.85)
  if (vol <= 0) {
    return
  }
  runWithRunningContext((ctx) => {
    scheduleClack(ctx, ctx.currentTime, vol, 1)
  })
}

export function playCallSfx(kind: CallSoundKind) {
  const vol = effectiveVolume(0.9)
  if (vol <= 0) {
    return
  }
  runWithRunningContext((ctx) => {
    const now = ctx.currentTime
    if (kind === 'peng') {
      scheduleClack(ctx, now, vol, 1.08)
      scheduleClack(ctx, now + 0.055, vol * 0.92, 1.24)
      return
    }
    if (kind === 'gang') {
      scheduleClack(ctx, now, vol, 0.94)
      scheduleClack(ctx, now + 0.05, vol * 0.95, 1.12)
      scheduleClack(ctx, now + 0.1, vol * 0.88, 1.32)
      scheduleTone(ctx, { freq: 523.25, start: now + 0.06, duration: 0.28, gain: vol * 0.18, type: 'triangle' })
      scheduleTone(ctx, { freq: 783.99, start: now + 0.09, duration: 0.34, gain: vol * 0.16, type: 'sine' })
      return
    }
    const notes =
      kind === 'zimo'
        ? [523.25, 659.25, 783.99, 987.77, 1046.5, 1318.51]
        : [523.25, 659.25, 783.99, 1046.5]
    scheduleClack(ctx, now, vol * 0.9, 1.05)
    notes.forEach((freq, idx) => {
      const start = now + 0.04 + idx * 0.068
      scheduleTone(ctx, {
        freq,
        type: idx === notes.length - 1 ? 'triangle' : 'sine',
        start,
        duration: idx === notes.length - 1 ? 0.56 : 0.3,
        gain: vol * (idx === notes.length - 1 ? 0.24 : 0.18),
        attack: 0.008,
      })
    })
  })
}

export function playTenpaiChime() {
  const vol = effectiveVolume(0.55)
  if (vol <= 0) {
    return
  }
  runWithRunningContext((ctx) => {
    const now = ctx.currentTime
    scheduleTone(ctx, { freq: 880, type: 'sine', start: now, duration: 0.18, gain: vol * 0.15 })
    scheduleTone(ctx, { freq: 1318.5, type: 'sine', start: now + 0.08, duration: 0.26, gain: vol * 0.16 })
  })
}

export function playCountdownTick(urgent = false) {
  const vol = effectiveVolume(urgent ? 0.55 : 0.36)
  if (vol <= 0) {
    return
  }
  runWithRunningContext((ctx) => {
    const now = ctx.currentTime
    scheduleTone(ctx, {
      freq: urgent ? 1140 : 880,
      endFreq: urgent ? 920 : 720,
      type: 'sine',
      start: now,
      duration: 0.036,
      gain: vol * 0.24,
      attack: 0.002,
    })
  })
}

export function stopActiveVoice() {
  voiceSequence += 1
  if (pendingVoiceTimer !== null && typeof window !== 'undefined') {
    window.clearTimeout(pendingVoiceTimer)
    pendingVoiceTimer = null
  }
  if (activeVoiceSource) {
    try {
      activeVoiceSource.stop()
      activeVoiceSource.disconnect()
    } catch {
      // already stopped
    }
    activeVoiceSource = null
  }
  if (activeHtmlAudio) {
    try {
      activeHtmlAudio.pause()
      activeHtmlAudio.currentTime = 0
    } catch {
      // ignore
    }
    activeHtmlAudio = null
  }
}

function voiceUrl(pack: Exclude<VoicePack, 'off'>, clipKey: string): string {
  const ext = pack === 'teochew' ? 'm4a' : 'mp3'
  return `/audio/${pack}/${clipKey}.${ext}`
}

function quickChatVoiceUrl(pack: Exclude<VoicePack, 'off'>, chatKey: string): string {
  // Cantonese uses authentic Cantonese voice lines; Mandarin & Teochew (until custom Teochew phrases are recorded) use Mandarin lines
  const resolved = pack === 'cantonese' ? 'cantonese' : 'mandarin'
  return `/audio/chat/${resolved}/${chatKey}.m4a`
}

function decodeAudioBufferCompat(ctx: AudioContext, raw: ArrayBuffer): Promise<AudioBuffer> {
  return new Promise<AudioBuffer>((resolve, reject) => {
    try {
      const maybePromise = ctx.decodeAudioData(
        raw.slice(0),
        (decoded) => resolve(decoded),
        (err) => reject(err),
      )
      if (maybePromise && typeof (maybePromise as Promise<AudioBuffer>).then === 'function') {
        void (maybePromise as Promise<AudioBuffer>).then(resolve, reject)
      }
    } catch (err) {
      reject(err)
    }
  })
}

async function loadVoiceBuffer(ctx: AudioContext, url: string): Promise<AudioBuffer | null> {
  const cached = decodedCache.get(url)
  if (cached) {
    return cached
  }
  const existing = pendingLoads.get(url)
  if (existing) {
    return existing
  }
  const loader = (async () => {
    try {
      if (typeof fetch !== 'function') {
        return null
      }
      const response = await fetch(url)
      if (!response.ok) {
        return null
      }
      const raw = await response.arrayBuffer()
      const decoded = await decodeAudioBufferCompat(ctx, raw)
      decodedCache.set(url, decoded)
      return decoded
    } catch {
      return null
    } finally {
      pendingLoads.delete(url)
    }
  })()
  pendingLoads.set(url, loader)
  return loader
}

function playViaHtmlAudio(url: string, vol: number, seq: number) {
  if (typeof Audio === 'undefined' || isJsdomEnv()) {
    return
  }
  try {
    if (seq !== voiceSequence) {
      return
    }
    const audio = unlockedVoiceAudio ?? new Audio()
    audio.pause()
    audio.src = url
    audio.currentTime = 0
    audio.volume = vol
    audio.onended = () => {
      if (activeHtmlAudio === audio) {
        activeHtmlAudio = null
      }
      scheduleBgmDuckRestore(160, seq)
    }
    activeHtmlAudio = audio
    void Promise.resolve(audio.play()).catch(() => {})
  } catch {
    // ignore playback errors (e.g. autoplay policy or test jsdom)
  }
}

export function playVoiceClip(clipKey: string, overridePack?: VoicePack) {
  const pack = overridePack ?? config.voicePack
  if (pack === 'off') {
    return
  }
  const vol = effectiveVolume(1)
  if (vol <= 0 || !clipKey) {
    return
  }
  stopActiveVoice()
  duckBgmForVoice(clipKey === 'zimo' || clipKey === 'hu' ? 1900 : clipKey === 'peng' || clipKey === 'gang' || clipKey === 'ting' ? 1550 : 1050)
  const seq = voiceSequence
  const url = voiceUrl(pack, clipKey)
  const ctx = ensureRunningContext()
  if (!ctx || typeof ctx.decodeAudioData !== 'function') {
    playViaHtmlAudio(url, vol, seq)
    return
  }
  const cached = decodedCache.get(url)
  if (cached) {
    playBuffer(ctx, cached, vol, seq, url)
    return
  }
  void loadVoiceBuffer(ctx, url).then((buffer) => {
    if (seq !== voiceSequence) {
      return
    }
    if (buffer) {
      playBuffer(ctx, buffer, effectiveVolume(1), seq, url)
    } else if (!isIosDevice()) {
      playViaHtmlAudio(url, effectiveVolume(1), seq)
    }
  })
}

function playBuffer(ctx: AudioContext, buffer: AudioBuffer, vol: number, seq: number, fallbackUrl?: string) {
  if (seq !== voiceSequence || vol <= 0) {
    return
  }
  const startNow = (runningCtx: AudioContext) => {
    if (seq !== voiceSequence || vol <= 0) {
      return
    }
    try {
      const src = runningCtx.createBufferSource()
      src.buffer = buffer
      const gain = runningCtx.createGain()
      gain.gain.setValueAtTime(vol, runningCtx.currentTime)
      src.connect(gain)
      gain.connect(runningCtx.destination)
      src.onended = () => {
        if (activeVoiceSource === src) {
          activeVoiceSource = null
        }
        scheduleBgmDuckRestore(160, seq)
      }
      activeVoiceSource = src
      src.start(0)
      if (Number.isFinite(buffer.duration) && buffer.duration > 0) {
        scheduleBgmDuckRestore(buffer.duration * 1000 + 180, seq)
      }
    } catch {
      if (fallbackUrl && !isIosDevice()) {
        playViaHtmlAudio(fallbackUrl, vol, seq)
      }
    }
  }
  if (isContextRunning(ctx)) {
    startNow(ctx)
    return
  }
  void Promise.resolve(ctx.resume())
    .then(() => {
      if (isContextRunning(ctx)) {
        startNow(ctx)
      } else if (fallbackUrl && !isIosDevice()) {
        playViaHtmlAudio(fallbackUrl, vol, seq)
      }
    })
    .catch(() => {
      if (fallbackUrl && !isIosDevice()) {
        playViaHtmlAudio(fallbackUrl, vol, seq)
      }
    })
}

export function preloadCoreVoices(pack?: VoicePack) {
  const target = pack ?? config.voicePack
  if (target === 'off' || !config.enabled || preloadedPacks.has(target)) {
    return
  }
  const ctx = getAudioContext()
  if (!ctx || typeof ctx.decodeAudioData !== 'function') {
    return
  }
  preloadedPacks.add(target)
  const coreKeys = [...CORE_CALL_CLIP_KEYS, '7z', '4p', '2s']
  const restKeys = ALL_TILE_CLIP_KEYS.filter((key) => !coreKeys.includes(key))
  const loadBatch = async (keys: string[]) => {
    await Promise.all(keys.map((key) => loadVoiceBuffer(ctx, voiceUrl(target, key))))
  }
  void (async () => {
    await loadBatch(coreKeys)
    if (isJsdomEnv()) {
      return
    }
    // Warm up remaining tile clips in gentle batches of 4 so first discard never stalls
    for (let i = 0; i < restKeys.length; i += 4) {
      if (!config.enabled || config.voicePack !== target) {
        preloadedPacks.delete(target)
        return
      }
      await loadBatch(restKeys.slice(i, i + 4))
    }
  })()
}

export function playDiscardSound(tile: string) {
  playTileDiscard()
  const key = tileToAudioKey(tile)
  if (!key || config.voicePack === 'off' || effectiveVolume(1) <= 0) {
    return
  }
  stopActiveVoice()
  if (typeof window === 'undefined') {
    return
  }
  pendingVoiceTimer = window.setTimeout(() => {
    pendingVoiceTimer = null
    playVoiceClip(key)
  }, 45)
}

export function playCallSound(kind: CallSoundKind) {
  playCallSfx(kind)
  const clipKey = kind === 'dianpao' ? 'hu' : kind
  if (config.voicePack === 'off' || effectiveVolume(1) <= 0) {
    return
  }
  playVoiceClip(clipKey)
}

export function playQuickChatVoice(text: string, overridePack?: VoicePack): boolean {
  const chatKey = quickPhraseToChatKey(text)
  if (!chatKey) {
    return false
  }
  const pack = overridePack ?? config.voicePack
  if (pack === 'off') {
    return false
  }
  const vol = effectiveVolume(1)
  if (vol <= 0) {
    return false
  }
  stopActiveVoice()
  duckBgmForVoice(2600)
  const seq = voiceSequence
  const url = quickChatVoiceUrl(pack, chatKey)
  const ctx = ensureRunningContext()
  if (!ctx || typeof ctx.decodeAudioData !== 'function') {
    playViaHtmlAudio(url, vol, seq)
    return true
  }
  const cached = decodedCache.get(url)
  if (cached) {
    playBuffer(ctx, cached, vol, seq, url)
    return true
  }
  void loadVoiceBuffer(ctx, url).then((buffer) => {
    if (seq !== voiceSequence) {
      return
    }
    if (buffer) {
      playBuffer(ctx, buffer, effectiveVolume(1), seq, url)
    } else if (!isIosDevice()) {
      playViaHtmlAudio(url, effectiveVolume(1), seq)
    }
  })
  return true
}

export function playVoicePreview(pack: VoicePack = config.voicePack) {
  if (!config.enabled) {
    return
  }
  playTileDiscard()
  if (pack === 'off') {
    return
  }
  const sampleClips = ['2s', '4p', '7z', 'peng', 'zimo']
  const chosen = sampleClips[Math.floor(Math.random() * sampleClips.length)]
  stopActiveVoice()
  if (typeof window === 'undefined') {
    return
  }
  pendingVoiceTimer = window.setTimeout(() => {
    pendingVoiceTimer = null
    playVoiceClip(chosen, pack)
  }, 50)
}

export function playPropSound(prop: 'flower' | 'cheers' | 'clock' | 'slipper') {
  const vol = effectiveVolume(0.75)
  if (vol <= 0) {
    return
  }
  runWithRunningContext((ctx) => {
    const now = ctx.currentTime
    if (prop === 'flower') {
      const notes = [523.25, 659.25, 783.99, 1046.5]
      notes.forEach((freq, i) => {
        scheduleTone(ctx, { freq, type: 'sine', start: now + i * 0.06, duration: 0.22, gain: vol * 0.22 })
      })
      return
    }
    if (prop === 'cheers') {
      scheduleTone(ctx, { freq: 2350, endFreq: 2150, type: 'sine', start: now, duration: 0.28, gain: vol * 0.26 })
      scheduleTone(ctx, { freq: 3520, endFreq: 3320, type: 'triangle', start: now + 0.015, duration: 0.2, gain: vol * 0.16 })
      return
    }
    if (prop === 'clock') {
      for (let i = 0; i < 4; i += 1) {
        const t = now + i * 0.085
        scheduleTone(ctx, { freq: i % 2 === 0 ? 1180 : 1520, type: 'square', start: t, duration: 0.06, gain: vol * 0.12 })
      }
      return
    }
    // slipper: cartoon whoosh + comic slap
    scheduleTone(ctx, { freq: 620, endFreq: 180, type: 'sawtooth', start: now, duration: 0.24, gain: vol * 0.14 })
    scheduleNoiseBurst(ctx, { start: now + 0.22, duration: 0.11, gain: vol * 0.34, filterType: 'bandpass', freq: 1450, q: 1.4 })
  })
}

let activeVoiceClipEl: HTMLAudioElement | null = null

export function playRecordedVoice(audioUrl: string): void {
  if (!audioUrl || typeof Audio === 'undefined') {
    return
  }
  const vol = effectiveVolume(1)
  if (vol <= 0) {
    return
  }
  try {
    if (activeVoiceClipEl) {
      activeVoiceClipEl.pause()
      activeVoiceClipEl.currentTime = 0
      activeVoiceClipEl = null
    }
    const resolved = /^https?:\/\//i.test(audioUrl) ? audioUrl : resolveApiUrl(audioUrl)
    const audio = new Audio(resolved)
    audio.volume = Math.min(1, Math.max(0.15, vol))
    activeVoiceClipEl = audio
    const restore = () => {
      if (activeVoiceClipEl === audio) {
        activeVoiceClipEl = null
      }
    }
    audio.addEventListener('ended', restore, { once: true })
    audio.addEventListener('error', restore, { once: true })
    void audio.play().catch(restore)
  } catch {
    // ignore playback failures
  }
}
