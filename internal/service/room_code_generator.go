package service

import (
	"os"
	"strconv"
	"sync"
	"time"
)

const (
	// roomCodeEpochMillis 表示房号雪花算法使用的毫秒级起始时间戳。
	roomCodeEpochMillis int64 = 1735689600000
	// roomCodeNodeBits 表示节点编号占用的位数。
	roomCodeNodeBits uint64 = 10
	// roomCodeSequenceBits 表示同毫秒内序列号占用的位数。
	roomCodeSequenceBits uint64 = 12
	// roomCodeNodeMask 表示节点编号可用的最大掩码。
	roomCodeNodeMask uint64 = (1 << roomCodeNodeBits) - 1
	// roomCodeSequenceMask 表示同毫秒内序列号可用的最大掩码。
	roomCodeSequenceMask uint64 = (1 << roomCodeSequenceBits) - 1
)

// roomCodeGenerator 表示房号生成器。
type roomCodeGenerator interface {
	// Next 生成下一个可用房号。
	Next() string
}

// roomCodeGeneratorFunc 表示基于函数适配的房号生成器。
type roomCodeGeneratorFunc func() string

// Next 调用底层函数生成下一个可用房号。
func (f roomCodeGeneratorFunc) Next() string {
	return f()
}

// snowflakeRoomCodeGenerator 表示纯数字雪花房号生成器。
type snowflakeRoomCodeGenerator struct {
	// mu 串行保护同毫秒序列号推进。
	mu sync.Mutex
	// nodeID 表示当前进程使用的节点编号。
	nodeID uint64
	// lastTimestamp 表示上次成功生成房号时的毫秒时间戳。
	lastTimestamp int64
	// sequence 表示同一毫秒内的递增序列号。
	sequence uint64
}

// newSnowflakeRoomCodeGenerator 创建默认房号雪花生成器。
func newSnowflakeRoomCodeGenerator() *snowflakeRoomCodeGenerator {
	return &snowflakeRoomCodeGenerator{nodeID: uint64(os.Getpid()) & roomCodeNodeMask}
}

// Next 生成下一个纯数字雪花房号。
func (g *snowflakeRoomCodeGenerator) Next() string {
	g.mu.Lock()
	defer g.mu.Unlock()

	timestamp := time.Now().UnixMilli()
	if timestamp < g.lastTimestamp {
		timestamp = g.lastTimestamp
	}
	if timestamp == g.lastTimestamp {
		g.sequence = (g.sequence + 1) & roomCodeSequenceMask
		if g.sequence == 0 {
			timestamp = g.waitNextTimestampLocked()
		}
	} else {
		g.sequence = 0
	}
	g.lastTimestamp = timestamp

	delta := uint64(timestamp - roomCodeEpochMillis)
	id := (delta << (roomCodeNodeBits + roomCodeSequenceBits)) | (g.nodeID << roomCodeSequenceBits) | g.sequence
	return strconv.FormatUint(id, 10)
}

// waitNextTimestampLocked 等待到下一毫秒后继续生成房号。
func (g *snowflakeRoomCodeGenerator) waitNextTimestampLocked() int64 {
	timestamp := time.Now().UnixMilli()
	for timestamp <= g.lastTimestamp {
		time.Sleep(time.Millisecond)
		timestamp = time.Now().UnixMilli()
	}
	return timestamp
}
