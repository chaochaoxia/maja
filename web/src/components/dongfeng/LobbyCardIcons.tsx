// 原创「塞狗红中」大厅主入口矢量图标（翠玉鎏金 / 朱砂红中主题）

export function CreateRoomEmblem({ size = 40 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 48 48" fill="none" aria-hidden="true">
      <defs>
        <linearGradient id="majaTileFace" x1="10" y1="6" x2="36" y2="42" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stopColor="#fffdf5" />
          <stop offset="72%" stopColor="#f2e4bf" />
          <stop offset="100%" stopColor="#d9c188" />
        </linearGradient>
        <linearGradient id="majaTileTop" x1="10" y1="5" x2="36" y2="12" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stopColor="#16a377" />
          <stop offset="100%" stopColor="#0b5c43" />
        </linearGradient>
      </defs>
      {/* 后方叠放副牌 */}
      <rect x="6" y="10" width="22" height="30" rx="5" transform="rotate(-11 6 10)" fill="#134e3a" stroke="#f5d682" strokeOpacity="0.65" strokeWidth="1.4" />
      {/* 前方立体红中牌 */}
      <g transform="rotate(6 26 24)">
        <rect x="14" y="7" width="24" height="33" rx="5.5" fill="#7c5d22" transform="translate(0 2.5)" opacity="0.55" />
        <rect x="14" y="7" width="24" height="33" rx="5.5" fill="url(#majaTileFace)" stroke="#fff7df" strokeWidth="1.3" />
        <path d="M14.6 12.2C14.6 9.3 16.9 7.6 19.6 7.6H32.4C35.1 7.6 37.4 9.3 37.4 12.2V13.4H14.6V12.2Z" fill="url(#majaTileTop)" />
        <text
          x="26"
          y="32"
          textAnchor="middle"
          fontSize="19"
          fontWeight="900"
          fill="#c81e1e"
          fontFamily="'PingFang SC', 'Songti SC', serif"
        >
          中
        </text>
      </g>
      {/* 右上角星芒 */}
      <path d="M41 6L42.3 9.7L46 11L42.3 12.3L41 16L39.7 12.3L36 11L39.7 9.7L41 6Z" fill="#fde68a" />
    </svg>
  )
}

export function OnlineRoomsEmblem({ size = 34 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 44 44" fill="none" aria-hidden="true">
      <defs>
        <linearGradient id="majaTableBg" x1="8" y1="8" x2="36" y2="36" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stopColor="#1c7a5a" />
          <stop offset="100%" stopColor="#0a3b2b" />
        </linearGradient>
      </defs>
      {/* 俯视翡翠麻将方桌 */}
      <rect x="9" y="9" width="26" height="26" rx="7" fill="url(#majaTableBg)" stroke="#7ce7bd" strokeWidth="1.6" />
      <rect x="13" y="13" width="18" height="18" rx="4" stroke="#f6df9b" strokeOpacity="0.45" strokeWidth="1.1" strokeDasharray="3 2" />
      {/* 桌面中心罗盘点 */}
      <circle cx="22" cy="22" r="3.5" fill="#f6df9b" />
      {/* 四方入座牌位 */}
      <rect x="18" y="3" width="8" height="4.5" rx="2" fill="#f8e3a3" />
      <rect x="18" y="36.5" width="8" height="4.5" rx="2" fill="#f8e3a3" />
      <rect x="3" y="18" width="4.5" height="8" rx="2" fill="#7ce7bd" />
      <rect x="36.5" y="18" width="4.5" height="8" rx="2" fill="#7ce7bd" />
    </svg>
  )
}

export function JoinRoomEmblem({ size = 34 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 44 44" fill="none" aria-hidden="true">
      <defs>
        <linearGradient id="majaKeyGold" x1="6" y1="10" x2="38" y2="34" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stopColor="#fff4c4" />
          <stop offset="55%" stopColor="#e6b84c" />
          <stop offset="100%" stopColor="#a37018" />
        </linearGradient>
      </defs>
      {/* 国风玉牌门框 + 鎏金房钥 */}
      <rect x="6" y="7" width="22" height="30" rx="5" fill="#2a210d" stroke="url(#majaKeyGold)" strokeWidth="1.6" />
      <rect x="10" y="11" width="14" height="22" rx="2.5" stroke="#f6df9b" strokeOpacity="0.35" strokeWidth="1.1" />
      {/* 房号三格 */}
      <rect x="12.5" y="15" width="9" height="3" rx="1.2" fill="#f6df9b" />
      <rect x="12.5" y="20.5" width="6" height="2.4" rx="1" fill="#e6b84c" opacity="0.7" />
      {/* 右下金色入局钥匙 */}
      <circle cx="31" cy="27" r="6" fill="#1d1607" stroke="url(#majaKeyGold)" strokeWidth="1.8" />
      <circle cx="31" cy="27" r="2.2" fill="#fde68a" />
      <path d="M35.5 31.5L40 36M38 34L40 32" stroke="#fde68a" strokeWidth="2.2" strokeLinecap="round" />
    </svg>
  )
}

export function SoloPlayEmblem({ size = 34 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 44 44" fill="none" aria-hidden="true">
      <defs>
        <linearGradient id="majaDogSky" x1="8" y1="6" x2="36" y2="38" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stopColor="#bae6fd" />
          <stop offset="100%" stopColor="#38bdf8" />
        </linearGradient>
      </defs>
      {/* 极简塞狗徽章轮廓 */}
      <path
        d="M11 16L13.5 7.5L19 13H25L30.5 7.5L33 16C36 18.5 37 22.5 35.5 27.5C33.8 33 28.5 36.5 22 36.5C15.5 36.5 10.2 33 8.5 27.5C7 22.5 8 18.5 11 16Z"
        fill="#0d2a36"
        stroke="url(#majaDogSky)"
        strokeWidth="1.6"
        strokeLinejoin="round"
      />
      {/* 塞狗经典一大一小逗比眼 */}
      <circle cx="16.5" cy="21" r="2.6" fill="#fffdf5" />
      <circle cx="16.8" cy="21" r="1.2" fill="#0b1f29" />
      <path d="M24.5 21H29.5" stroke="#fffdf5" strokeWidth="2.1" strokeLinecap="round" />
      {/* 嘴里叼着的迷你红中牌 */}
      <rect x="16.5" y="25.5" width="11" height="13" rx="2.5" fill="#fbf3df" stroke="#f59e0b" strokeWidth="1.2" />
      <rect x="16.5" y="25.5" width="11" height="2.6" rx="1.2" fill="#0f766e" />
      <text
        x="22"
        y="35.8"
        textAnchor="middle"
        fontSize="8.5"
        fontWeight="900"
        fill="#dc2626"
        fontFamily="'PingFang SC', serif"
      >
        中
      </text>
    </svg>
  )
}
