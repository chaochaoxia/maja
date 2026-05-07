package runtime

import "sync"

// Registry 管理所有活跃房间的运行时实例。
type Registry struct {
	// mu 用于保护房间运行时注册表的并发访问。
	mu sync.Mutex
	// rooms 表示按房间编码索引的运行时容器集合。
	rooms map[string]*RoomRuntime
}

// NewRegistry 创建新的运行时注册表。
func NewRegistry() *Registry {
	return &Registry{rooms: map[string]*RoomRuntime{}}
}

// GetOrCreate 按房号获取运行时；若不存在则创建新实例。
func (r *Registry) GetOrCreate(roomCode string) *RoomRuntime {
	r.mu.Lock()
	defer r.mu.Unlock()

	room, ok := r.rooms[roomCode]
	if ok {
		return room
	}

	room = &RoomRuntime{}
	r.rooms[roomCode] = room
	return room
}

// Delete 删除指定房间的运行时实例。
func (r *Registry) Delete(roomCode string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.rooms, roomCode)
}
