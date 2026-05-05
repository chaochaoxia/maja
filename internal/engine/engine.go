package engine

// Engine 是单局状态推进器，负责根据规则推进牌局状态。
type Engine struct{}

// New 创建一个新的牌局引擎实例。
func New() *Engine {
    return &Engine{}
}
