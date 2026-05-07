package service

// fixedRoomCodeGenerator 表示测试中使用的固定房号生成器。
type fixedRoomCodeGenerator struct {
	// codes 表示按顺序返回的测试房号列表。
	codes []string
	// index 表示当前已消费到的位置。
	index int
}

// Next 返回下一个固定测试房号。
func (g *fixedRoomCodeGenerator) Next() string {
	if len(g.codes) == 0 {
		return "824613"
	}
	if g.index >= len(g.codes) {
		return g.codes[len(g.codes)-1]
	}
	code := g.codes[g.index]
	g.index++
	return code
}
