import { useRef, useState } from 'react'
import { Check, Shuffle, Upload } from 'lucide-react'
import { AVATAR_OPTIONS, avatarImageSrc, avatarName, compressAvatarFileToBase64, isCustomAvatarDataURL } from './avatars'

type Props = {
  value: string
  allowRandom?: boolean
  allowUpload?: boolean
  showPreview?: boolean
  previewLevelClass?: string
  label?: string
  disabled?: boolean
  compact?: boolean
  onUploadError?: (message: string) => void
  onChange: (avatar: string) => void
}

export function AvatarPicker({
  value,
  allowRandom = false,
  allowUpload = false,
  showPreview = false,
  previewLevelClass = '',
  label,
  disabled = false,
  compact = false,
  onUploadError,
  onChange,
}: Props) {
  const fileInputRef = useRef<HTMLInputElement>(null)
  const [uploading, setUploading] = useState(false)
  const customAvatar = isCustomAvatarDataURL(value) ? value : ''
  const previewSrc = avatarImageSrc(value)
  const selectedLabel = customAvatar ? '自定义上传头像' : avatarName(value) ?? '随机分配头像'

  const handleFileChange = async (file: File | undefined) => {
    if (!file) {
      return
    }
    onUploadError?.('')
    setUploading(true)
    try {
      const base64 = await compressAvatarFileToBase64(file)
      onChange(base64)
    } catch (err) {
      onUploadError?.(err instanceof Error ? err.message : '头像处理失败')
    } finally {
      setUploading(false)
      if (fileInputRef.current) {
        fileInputRef.current.value = ''
      }
    }
  }

  return (
    <div className={`df-avatar-picker${compact ? ' is-compact' : ''}`}>
      {allowUpload ? (
        <input
          ref={fileInputRef}
          type="file"
          accept="image/jpeg,image/png,image/webp"
          className="df-visually-hidden"
          aria-label="上传自定义头像"
          disabled={disabled || uploading}
          onChange={(event) => void handleFileChange(event.target.files?.[0])}
        />
      ) : null}

      {showPreview ? (
        <div className="df-avatar-preview-box" aria-label="头像预览框">
          <div className={`df-avatar-preview-frame${previewSrc ? ' has-photo' : ''}${previewLevelClass ? ` ${previewLevelClass}` : ''}`}>
            {previewSrc ? (
              <img src={previewSrc} alt="当前头像预览" draggable={false} />
            ) : (
              <Shuffle size={22} className="df-avatar-preview-placeholder" aria-hidden="true" />
            )}
          </div>
          <div className="df-avatar-preview-copy">
            <strong>{selectedLabel}</strong>
            <small>
              {customAvatar
                ? '已压缩为 Base64 保存（原图 ≤ 2MB）'
                : previewSrc
                  ? '点击下方可切换其他头像或上传图片'
                  : '未选择时将在入局时随机分配'}
            </small>
            <div className="df-avatar-picker-actions">
              {allowUpload ? (
                <button
                  type="button"
                  className={customAvatar ? 'df-upload-chip is-selected' : 'df-upload-chip'}
                  disabled={disabled || uploading}
                  onClick={() => fileInputRef.current?.click()}
                >
                  <Upload size={12} aria-hidden="true" />
                  <span>{uploading ? '压缩中…' : customAvatar ? '重新上传' : '上传头像'}</span>
                </button>
              ) : null}
              {allowRandom ? (
                <button
                  type="button"
                  className={value === '' ? 'df-random-chip is-selected' : 'df-random-chip'}
                  disabled={disabled || uploading}
                  onClick={() => onChange('')}
                >
                  <Shuffle size={12} aria-hidden="true" />
                  <span>{value === '' ? '随机分配' : '改回随机'}</span>
                </button>
              ) : null}
            </div>
          </div>
        </div>
      ) : (
        <div className="df-avatar-picker-head">
          <span>{label ?? (allowUpload ? '上传自定义头像或 8 选 1' : '选择头像（8 选 1）')}</span>
          <div className="df-avatar-picker-actions">
            {allowUpload ? (
              <button
                type="button"
                className={customAvatar ? 'df-upload-chip is-selected' : 'df-upload-chip'}
                disabled={disabled || uploading}
                onClick={() => fileInputRef.current?.click()}
              >
                <Upload size={12} aria-hidden="true" />
                <span>{uploading ? '压缩中…' : customAvatar ? '更换图片' : '上传头像'}</span>
              </button>
            ) : null}
            {allowRandom ? (
              <button
                type="button"
                className={value === '' ? 'df-random-chip is-selected' : 'df-random-chip'}
                disabled={disabled || uploading}
                onClick={() => onChange('')}
              >
                <Shuffle size={12} aria-hidden="true" />
                <span>{value === '' ? '随机分配' : '改回随机'}</span>
              </button>
            ) : null}
          </div>
        </div>
      )}

      <div className="df-avatar-grid" role="group" aria-label="选择头像">
        {AVATAR_OPTIONS.map((item) => {
          const isSelected = value === item.id
          return (
            <button
              key={item.id}
              type="button"
              className={['df-avatar-option', isSelected ? 'is-selected' : ''].filter(Boolean).join(' ')}
              disabled={disabled || uploading}
              aria-pressed={isSelected}
              aria-label={item.name}
              onClick={() => {
                if (allowRandom && isSelected) {
                  onChange('')
                  return
                }
                onChange(item.id)
              }}
            >
              <span className="df-avatar-option-frame">
                <img src={item.src} alt={item.name} draggable={false} />
                {isSelected ? (
                  <span className="df-avatar-option-mark" aria-hidden="true">
                    <Check size={12} />
                  </span>
                ) : null}
              </span>
              <small>{item.name}</small>
            </button>
          )
        })}
      </div>
    </div>
  )
}
