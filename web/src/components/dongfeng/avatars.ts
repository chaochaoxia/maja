export type AvatarOption = {
  id: string
  name: string
  src: string
}

export const AVATAR_OPTIONS: AvatarOption[] = [
  { id: 'avatar-1', name: '呆头鸭', src: '/avatars/avatar-1.jpg' },
  { id: 'avatar-2', name: '懵逼猫', src: '/avatars/avatar-2.svg' },
  { id: 'avatar-3', name: '发财蛙', src: '/avatars/avatar-3.jpg' },
  { id: 'avatar-4', name: '胡牌狗', src: '/avatars/avatar-4.jpg' },
  { id: 'avatar-5', name: '熬夜熊', src: '/avatars/avatar-5.svg' },
  { id: 'avatar-6', name: '偷牌鼠', src: '/avatars/avatar-6.svg' },
  { id: 'avatar-7', name: '外星雀', src: '/avatars/avatar-7.svg' },
  { id: 'avatar-8', name: '咸鱼王', src: '/avatars/avatar-8.svg' },
]

export const MAX_UPLOAD_RAW_BYTES = 2 * 1024 * 1024 // 2 MB 原图限制
export const MAX_AVATAR_BASE64_BYTES = 200 * 1024 // 200 KB 压缩后限制

const AVATAR_BY_ID = new Map(AVATAR_OPTIONS.map((item) => [item.id, item]))

export function isCustomAvatarDataURL(avatar?: string): boolean {
  if (!avatar) {
    return false
  }
  return /^data:image\/(jpeg|jpg|png|webp);base64,/i.test(avatar)
}

export function avatarImageSrc(avatar?: string): string | undefined {
  if (!avatar) {
    return undefined
  }
  if (isCustomAvatarDataURL(avatar)) {
    return avatar
  }
  return AVATAR_BY_ID.get(avatar)?.src
}

export function avatarName(avatar?: string): string | undefined {
  if (!avatar) {
    return undefined
  }
  if (isCustomAvatarDataURL(avatar)) {
    return '自定义头像'
  }
  return AVATAR_BY_ID.get(avatar)?.name
}

export function pickRandomPresetAvatar(): string {
  const index = Math.floor(Math.random() * AVATAR_OPTIONS.length)
  return AVATAR_OPTIONS[index]?.id ?? 'avatar-1'
}

function base64DecodedByteLength(dataUrl: string): number {
  const comma = dataUrl.indexOf(',')
  if (comma === -1) {
    return 0
  }
  const b64 = dataUrl.slice(comma + 1)
  const padding = b64.endsWith('==') ? 2 : b64.endsWith('=') ? 1 : 0
  return Math.floor((b64.length * 3) / 4) - padding
}

export async function compressAvatarFileToBase64(file: File): Promise<string> {
  const allowedTypes = ['image/jpeg', 'image/jpg', 'image/png', 'image/webp']
  if (!allowedTypes.includes(file.type.toLowerCase())) {
    throw new Error('仅支持上传 JPG、PNG 或 WebP 格式的图片')
  }
  if (file.size > MAX_UPLOAD_RAW_BYTES) {
    throw new Error('所选图片不能超过 2MB，请换一张小图')
  }

  const rawDataUrl = await new Promise<string>((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => {
      if (typeof reader.result === 'string') {
        resolve(reader.result)
      } else {
        reject(new Error('读取图片失败'))
      }
    }
    reader.onerror = () => reject(new Error('读取图片失败'))
    reader.readAsDataURL(file)
  })

  // 测试环境（jsdom）或无 canvas 绘图能力时，小图直接校验大小后返回 Base64。
  if (typeof document === 'undefined' || typeof Image === 'undefined') {
    if (base64DecodedByteLength(rawDataUrl) > MAX_AVATAR_BASE64_BYTES) {
      throw new Error('图片体积超过 200KB 限制，请压缩后再上传')
    }
    return rawDataUrl
  }

  try {
    const img = await new Promise<HTMLImageElement>((resolve, reject) => {
      const el = new Image()
      el.onload = () => resolve(el)
      el.onerror = () => reject(new Error('图片解析失败'))
      el.src = rawDataUrl
    })

    const size = 160
    const canvas = document.createElement('canvas')
    canvas.width = size
    canvas.height = size
    const ctx = canvas.getContext('2d')
    if (!ctx) {
      if (base64DecodedByteLength(rawDataUrl) > MAX_AVATAR_BASE64_BYTES) {
        throw new Error('图片体积超过 200KB 限制，请压缩后再上传')
      }
      return rawDataUrl
    }

    const cropSide = Math.min(img.width, img.height)
    const sx = (img.width - cropSide) / 2
    const sy = (img.height - cropSide) / 2
    ctx.drawImage(img, sx, sy, cropSide, cropSide, 0, 0, size, size)

    for (const quality of [0.82, 0.68, 0.52]) {
      const encoded = canvas.toDataURL('image/jpeg', quality)
      if (base64DecodedByteLength(encoded) <= MAX_AVATAR_BASE64_BYTES) {
        return encoded
      }
    }
    throw new Error('头像压缩后仍超过 200KB，请换一张更简洁的图片')
  } catch (err) {
    if (err instanceof Error && err.message.includes('200KB')) {
      throw err
    }
    if (base64DecodedByteLength(rawDataUrl) <= MAX_AVATAR_BASE64_BYTES) {
      return rawDataUrl
    }
    throw new Error('图片体积超过 200KB 限制，请压缩后再上传')
  }
}
