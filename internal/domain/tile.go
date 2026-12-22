package domain

// Tile 表示一张牌的编码值。
type Tile string

// DisplayLabel 将内部牌编码（如 "1W"、"5B"、"中"）转换为前端展示牌面文案。
func (t Tile) DisplayLabel() string {
	code := string(t)
	if code == "" || code == "东" || code == "南" || code == "西" || code == "北" || code == "中" || code == "发" || code == "白" {
		return code
	}
	if len(code) != 2 {
		return code
	}
	switch code[1] {
	case 'W':
		return string(code[0]) + "万"
	case 'T':
		return string(code[0]) + "条"
	case 'B':
		return string(code[0]) + "筒"
	default:
		return code
	}
}

// HandState 表示单个座位在一小局中的手牌与公开牌状态。
type HandState struct {
	// ConcealedTiles 表示当前仍保留在手里的暗手牌。
	ConcealedTiles []Tile
	// Melds 表示当前已经公开形成的副露牌组。
	Melds [][]Tile
	// DiscardedTiles 表示该座位本局已经打出的弃牌序列。
	DiscardedTiles []Tile
	// Ting 表示该座位当前是否处于听牌状态。
	Ting bool
	// LatestDraw 表示该座位最近一次摸到的牌。
	LatestDraw Tile
}
