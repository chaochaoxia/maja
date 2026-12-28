import { useEffect, useState } from 'react'
import { Award, Check, KeyRound, LogOut, Medal, RotateCcw, Save, Sparkles, User, X } from 'lucide-react'
import * as api from '../../lib/api'
import { playCallSound } from '../../lib/sound'
import type { TableEffect, TableEffectKind, UserProfile } from '../../types/protocol'
import { AchievementIcon, achievementTierClass, achievementTierLabel } from './AchievementIcon'
import { AvatarPicker } from './AvatarPicker'
import { avatarImageSrc } from './avatars'
import { CallEffectOverlay } from './CallEffectOverlay'
import { LevelBadge } from './LevelBadge'
import { LEVEL_TIERS, levelClassName } from './levels'

const PREVIEW_KINDS: Array<{ id: TableEffectKind; label: string; subLabel?: string; tile: string; pattern?: string; mult?: number }> = [
  { id: 'peng', label: '碰', subLabel: '碰', tile: '5万' },
  { id: 'gang', label: '杠', subLabel: '暗杠', tile: '中' },
  { id: 'dianpao', label: '点炮', subLabel: '点炮胡', tile: '8筒', pattern: '碰碰胡', mult: 2 },
  { id: 'zimo', label: '自摸', subLabel: '无红中自摸', tile: '中', pattern: '清一色', mult: 2 },
]

type Props = {
  open: boolean
  user: UserProfile
  initialTab?: 'profile' | 'password' | 'levels' | 'achievements'
  onClose: () => void
  onUpdated: (user: UserProfile) => void
  onLogout?: () => void | Promise<void>
}

export function ProfileModal({ open, user, initialTab = 'profile', onClose, onUpdated, onLogout }: Props) {
  const [tab, setTab] = useState<'profile' | 'password' | 'levels' | 'achievements'>(initialTab)
  const [nickname, setNickname] = useState(user.nickname)
  const [avatar, setAvatar] = useState(user.avatar)
  const [oldPassword, setOldPassword] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [error, setError] = useState('')
  const [savedTip, setSavedTip] = useState('')
  const [saving, setSaving] = useState(false)
  const [confirmingLogout, setConfirmingLogout] = useState(false)
  const [previewLevel, setPreviewLevel] = useState<number | null>(null)
  const [previewKind, setPreviewKind] = useState<TableEffectKind>('zimo')
  const [previewNonce, setPreviewNonce] = useState(0)

  useEffect(() => {
    if (open) {
      setTab(initialTab)
      setNickname(user.nickname)
      setAvatar(user.avatar)
      setOldPassword('')
      setNewPassword('')
      setConfirmPassword('')
      setError('')
      setSavedTip('')
      setConfirmingLogout(false)
      setPreviewLevel(null)
    }
  }, [initialTab, open, user.avatar, user.nickname])

  if (!open) {
    return null
  }

  const lvClass = levelClassName(user.level)
  const avatarSrc = avatarImageSrc(avatar || user.avatar)
  const spanExp = Math.max(1, user.nextLevelExp - user.currentLevelExp)
  const pct = user.maxLevel ? 100 : Math.min(100, Math.max(0, Math.round(((user.exp - user.currentLevelExp) / spanExp) * 100)))

  const switchTab = (next: 'profile' | 'password' | 'levels' | 'achievements') => {
    setTab(next)
    setError('')
    setSavedTip('')
  }

  const handleSaveProfile = async () => {
    const trimmed = nickname.trim()
    if (!trimmed) {
      setError('昵称不能为空')
      return
    }
    setError('')
    setSavedTip('')
    setSaving(true)
    try {
      const updated = await api.updateAccountProfile({
        nickname: trimmed,
        avatar: avatar || undefined,
      })
      onUpdated(updated)
      setSavedTip('个人信息已保存')
    } catch (err) {
      setError(err instanceof Error ? err.message : '保存资料失败')
    } finally {
      setSaving(false)
    }
  }

  const handleChangePassword = async () => {
    if (!oldPassword) {
      setError('请输入原密码')
      return
    }
    if (newPassword.length < 6) {
      setError('新密码长度至少 6 位')
      return
    }
    if (newPassword !== confirmPassword) {
      setError('两次输入的新密码不一致')
      return
    }
    setError('')
    setSavedTip('')
    setSaving(true)
    try {
      await api.changeAccountPassword({
        oldPassword,
        newPassword,
        confirmPassword,
      })
      setOldPassword('')
      setNewPassword('')
      setConfirmPassword('')
      setSavedTip('密码修改成功，下次登录请使用新密码')
    } catch (err) {
      setError(err instanceof Error ? err.message : '修改密码失败')
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="df-modal-backdrop df-profile-backdrop" role="dialog" aria-modal="true" aria-label="个人信息与等级" onClick={onClose}>
      <div className="df-modal-panel df-profile-modal" data-tab={tab} onClick={(event) => event.stopPropagation()}>
        <header className="df-modal-header">
          <div className="df-settings-tabs">
            <button type="button" className={tab === 'profile' ? 'is-active' : undefined} onClick={() => switchTab('profile')}>
              <User size={14} />
              <span>个人信息</span>
            </button>
            <button type="button" className={tab === 'password' ? 'is-active' : undefined} onClick={() => switchTab('password')}>
              <KeyRound size={14} />
              <span>修改密码</span>
            </button>
            <button type="button" className={tab === 'levels' ? 'is-active' : undefined} onClick={() => switchTab('levels')}>
              <Award size={14} />
              <span>等级图鉴</span>
            </button>
            <button type="button" className={tab === 'achievements' ? 'is-active' : undefined} onClick={() => switchTab('achievements')}>
              <Medal size={14} />
              <span>成就徽章</span>
            </button>
          </div>
          <button type="button" className="df-icon-close" aria-label="关闭资料弹窗" onClick={onClose}>
            <X size={18} />
          </button>
        </header>

        <div className={`df-profile-banner ${lvClass}`}>
          <span className={`df-profile-avatar-ring ${lvClass}`}>
            {avatarSrc ? <img src={avatarSrc} alt={user.nickname} /> : <b>{user.nickname.slice(0, 1)}</b>}
          </span>
          <div className="df-profile-banner-info">
            <div className="df-profile-name-line">
              <strong>{nickname.trim() || user.nickname}</strong>
              <LevelBadge level={user.level} title={user.title} showTitle size="md" />
            </div>
            <small>
              账号：{user.username}
              {user.friendCode ? ` · 好友号：${user.friendCode}` : ''}
            </small>
            <div className="df-exp-bar-wrap" aria-label="升级经验条">
              <div className="df-exp-bar">
                <span style={{ width: `${pct}%` }} />
              </div>
              <em>{user.maxLevel ? `MAX · ${user.exp}` : `${user.exp} / ${user.nextLevelExp}`}</em>
            </div>
          </div>
        </div>

        {tab === 'profile' ? (
          <div className="df-profile-body df-profile-edit-layout">
            <label className="df-field-group df-profile-nick-field">
              <span>自定义昵称</span>
              <div className="df-input-wrap">
                <User size={16} className="df-input-icon" aria-hidden="true" />
                <input
                  aria-label="自定义昵称"
                  maxLength={16}
                  value={nickname}
                  onChange={(event) => setNickname(event.target.value)}
                />
              </div>
            </label>

            <AvatarPicker
              value={avatar}
              allowUpload
              showPreview
              previewLevelClass={lvClass}
              compact
              disabled={saving}
              onUploadError={setError}
              onChange={(next) => {
                setError('')
                setAvatar(next)
              }}
            />

            {error ? (
              <p className="df-alert df-inline-alert" role="alert">
                {error}
              </p>
            ) : null}
            {savedTip ? (
              <p className="df-success-tip" role="status">
                <Check size={14} aria-hidden="true" />
                {savedTip}
              </p>
            ) : null}

            <div className="df-profile-footer-row">
              <div className="df-modal-actions">
                <button type="button" className="df-btn df-btn-primary" disabled={saving} onClick={() => void handleSaveProfile()}>
                  <Save size={15} aria-hidden="true" />
                  {saving ? '保存中…' : '保存资料'}
                </button>
                <button type="button" className="df-btn df-btn-ghost" onClick={onClose}>
                  关闭
                </button>
              </div>
              {onLogout ? (
                <div className="df-profile-logout-bar">
                  {confirmingLogout ? (
                    <>
                      <span>确定要退出当前账号吗？</span>
                      <div className="df-profile-logout-confirm">
                        <button
                          type="button"
                          className="df-btn df-btn-danger df-profile-logout-btn"
                          disabled={saving}
                          onClick={() => void onLogout()}
                        >
                          <LogOut size={14} aria-hidden="true" />
                          确认退出登录
                        </button>
                        <button
                          type="button"
                          className="df-btn df-btn-ghost df-profile-logout-btn"
                          onClick={() => setConfirmingLogout(false)}
                        >
                          取消
                        </button>
                      </div>
                    </>
                  ) : (
                    <button
                      type="button"
                      className="df-btn df-btn-danger df-profile-logout-btn"
                      disabled={saving}
                      onClick={() => setConfirmingLogout(true)}
                    >
                      <LogOut size={14} aria-hidden="true" />
                      退出登录
                    </button>
                  )}
                </div>
              ) : null}
            </div>
          </div>
        ) : null}

        {tab === 'password' ? (
          <form
            className="df-profile-body df-password-form"
            onSubmit={(event) => {
              event.preventDefault()
              void handleChangePassword()
            }}
          >
            <label className="df-field-group">
              <span>原密码</span>
              <div className="df-input-wrap">
                <KeyRound size={16} className="df-input-icon" aria-hidden="true" />
                <input
                  aria-label="原密码"
                  type="password"
                  placeholder="请输入当前密码"
                  autoComplete="current-password"
                  maxLength={64}
                  value={oldPassword}
                  onChange={(event) => setOldPassword(event.target.value)}
                />
              </div>
            </label>

            <label className="df-field-group">
              <span>新密码</span>
              <div className="df-input-wrap">
                <KeyRound size={16} className="df-input-icon" aria-hidden="true" />
                <input
                  aria-label="新密码"
                  type="password"
                  placeholder="6-64 位新密码"
                  autoComplete="new-password"
                  maxLength={64}
                  value={newPassword}
                  onChange={(event) => setNewPassword(event.target.value)}
                />
              </div>
            </label>

            <label className="df-field-group">
              <span>确认新密码</span>
              <div className="df-input-wrap">
                <KeyRound size={16} className="df-input-icon" aria-hidden="true" />
                <input
                  aria-label="确认新密码"
                  type="password"
                  placeholder="再次输入新密码"
                  autoComplete="new-password"
                  maxLength={64}
                  value={confirmPassword}
                  onChange={(event) => setConfirmPassword(event.target.value)}
                />
              </div>
            </label>

            {error ? (
              <p className="df-alert df-inline-alert" role="alert">
                {error}
              </p>
            ) : null}
            {savedTip ? (
              <p className="df-success-tip" role="status">
                <Check size={14} aria-hidden="true" />
                {savedTip}
              </p>
            ) : null}

            <div className="df-modal-actions">
              <button type="submit" className="df-btn df-btn-primary" disabled={saving}>
                <KeyRound size={15} aria-hidden="true" />
                {saving ? '提交中…' : '确认修改密码'}
              </button>
              <button type="button" className="df-btn df-btn-ghost" onClick={onClose}>
                关闭
              </button>
            </div>
          </form>
        ) : null}

        {tab === 'levels' ? (
          <div className="df-levels-body">
            <p className="df-levels-rule-tip">每局 +1 EXP · 胡牌额外 +1 EXP</p>
            {previewLevel !== null ? (() => {
              const tierMeta = LEVEL_TIERS.find((item) => item.level === previewLevel) ?? LEVEL_TIERS[0]
              const kindMeta = PREVIEW_KINDS.find((item) => item.id === previewKind) ?? PREVIEW_KINDS[3]
              const previewEffect: TableEffect = {
                id: `preview-lv${tierMeta.level}-${previewKind}-${previewNonce}`,
                roomCode: 'preview',
                kind: previewKind,
                subLabel: kindMeta.subLabel,
                actorSeat: 0,
                actorName: nickname.trim() || user.nickname,
                actorAvatar: avatar || user.avatar,
                actorLevel: tierMeta.level,
                actorTitle: tierMeta.title,
                sourceSeat: previewKind === 'dianpao' || previewKind === 'peng' ? 2 : undefined,
                sourceName: previewKind === 'dianpao' ? '对家' : undefined,
                tile: kindMeta.tile,
                patternLabel: kindMeta.pattern,
                multiplier: kindMeta.mult,
              }
              return (
                <div className="df-vfx-preview-wrap" aria-label="特效预览面板">
                  <div className="df-vfx-preview-controls">
                    <div className="df-vfx-preview-kinds" role="group" aria-label="切换预览动作">
                      {PREVIEW_KINDS.map((item) => (
                        <button
                          key={item.id}
                          type="button"
                          className={previewKind === item.id ? 'df-vfx-preview-kind-btn is-active' : 'df-vfx-preview-kind-btn'}
                          onClick={() => {
                            setPreviewKind(item.id)
                            setPreviewNonce((n) => n + 1)
                            playCallSound(item.id)
                          }}
                        >
                          {item.label}
                        </button>
                      ))}
                    </div>
                    <div className="df-vfx-preview-kinds">
                      <button
                        type="button"
                        className="df-level-preview-btn"
                        onClick={() => {
                          setPreviewNonce((n) => n + 1)
                          playCallSound(previewKind)
                        }}
                      >
                        <RotateCcw size={11} aria-hidden="true" />
                        重播
                      </button>
                      <button
                        type="button"
                        className="df-level-preview-btn"
                        onClick={() => setPreviewLevel(null)}
                      >
                        收起
                      </button>
                    </div>
                  </div>
                  <div className="df-vfx-preview-stage">
                    <CallEffectOverlay effect={previewEffect} selfSeat={0} quality="fancy" />
                  </div>
                </div>
              )
            })() : null}
            <ol className="df-levels-list">
              {LEVEL_TIERS.map((tier) => {
                const unlocked = user.level >= tier.level
                const current = user.level === tier.level
                return (
                  <li
                    key={tier.level}
                    className={[
                      'df-level-row',
                      levelClassName(tier.level),
                      unlocked ? 'is-unlocked' : 'is-locked',
                      current ? 'is-current' : '',
                    ]
                      .filter(Boolean)
                      .join(' ')}
                  >
                    <LevelBadge level={tier.level} title={tier.title} showTitle size="sm" />
                    <div className="df-level-row-copy">
                      <strong>{tier.styleName}</strong>
                      <small>{tier.perk}</small>
                    </div>
                    <div className="df-level-row-right">
                      <span className="df-level-row-exp">{current ? '当前等级' : `${tier.minExp} EXP`}</span>
                      <button
                        type="button"
                        className="df-level-preview-btn"
                        aria-label={`预览 LV.${tier.level} 特效`}
                        onClick={() => {
                          setPreviewLevel(tier.level)
                          setPreviewNonce((n) => n + 1)
                          playCallSound(previewKind)
                        }}
                      >
                        <Sparkles size={11} aria-hidden="true" />
                        预览特效
                      </button>
                    </div>
                  </li>
                )
              })}
            </ol>
          </div>
        ) : null}

        {tab === 'achievements' ? (
          <div className="df-profile-body df-ach-wall" aria-label="成就徽章墙">
            {(() => {
              const all = user.achievements ?? []
              const unlockedCount = all.filter((item) => item.unlocked).length
              const tiered = all.filter((item) => item.category === 'tiered')
              const legends = all.filter((item) => item.category === 'legend')
              return (
                <>
                  <div className="df-ach-summary">
                    <span>
                      已点亮 <b>{unlockedCount}</b> / {all.length || 12}
                    </span>
                  </div>

                  {tiered.length > 0 ? (
                    <section className="df-ach-section">
                      <h4>进阶徽章</h4>
                      <div className="df-ach-grid">
                        {tiered.map((badge) => {
                          const target = Math.max(1, badge.nextTarget)
                          const ratio = badge.tier >= badge.maxTier ? 100 : Math.min(100, Math.round((badge.progress / target) * 100))
                          return (
                            <article key={badge.id} className={`df-ach-card ${achievementTierClass(badge.tier)}`}>
                              <AchievementIcon id={badge.id} tier={badge.tier} size={46} />
                              <div className="df-ach-meta">
                                <div className="df-ach-name-row">
                                  <strong>{badge.name}</strong>
                                  <em className={`df-ach-tier-pill ${achievementTierClass(badge.tier)}`}>
                                    {achievementTierLabel(badge.tier, badge.category)}
                                  </em>
                                </div>
                                <small>{badge.description}</small>
                                <div className="df-ach-progress">
                                  <div className="df-ach-progress-bar">
                                    <span style={{ width: `${ratio}%` }} />
                                  </div>
                                  <b>{badge.tier >= badge.maxTier ? `满阶 · ${badge.progress}` : `${badge.progress}/${badge.nextTarget}`}</b>
                                </div>
                              </div>
                            </article>
                          )
                        })}
                      </div>
                    </section>
                  ) : null}

                  {legends.length > 0 ? (
                    <section className="df-ach-section">
                      <h4>名场面徽章</h4>
                      <div className="df-ach-grid">
                        {legends.map((badge) => (
                          <article key={badge.id} className={`df-ach-card ${achievementTierClass(badge.tier)}`}>
                            <AchievementIcon id={badge.id} tier={badge.tier} size={46} />
                            <div className="df-ach-meta">
                              <div className="df-ach-name-row">
                                <strong>{badge.name}</strong>
                                <em className={`df-ach-tier-pill ${achievementTierClass(badge.tier)}`}>
                                  {achievementTierLabel(badge.tier, badge.category)}
                                </em>
                              </div>
                              <small>{badge.description}</small>
                            </div>
                          </article>
                        ))}
                      </div>
                    </section>
                  ) : null}
                </>
              )
            })()}
          </div>
        ) : null}
      </div>
    </div>
  )
}
