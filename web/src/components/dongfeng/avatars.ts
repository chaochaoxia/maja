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

const AVATAR_BY_ID = new Map(AVATAR_OPTIONS.map((item) => [item.id, item]))

export function avatarImageSrc(avatar?: string): string | undefined {
  if (!avatar) {
    return undefined
  }
  return AVATAR_BY_ID.get(avatar)?.src
}

export function avatarName(avatar?: string): string | undefined {
  if (!avatar) {
    return undefined
  }
  return AVATAR_BY_ID.get(avatar)?.name
}
