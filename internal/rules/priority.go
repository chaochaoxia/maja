package rules

var priorityMap = map[string]int{
    "pass": 0,
    "pong": 1,
    "ming_kong": 2,
    "hu": 3,
}

// ComparePriority 比较两个响应动作的优先级，返回值越大表示 left 优先级越高。
func ComparePriority(left string, right string) int {
    return priorityMap[left] - priorityMap[right]
}

// ResolveClockwiseTie 在同优先级动作中，按当前活跃座位环从出牌者下家起顺时针决定获胜座位。
func ResolveClockwiseTie(sourceSeat int, candidates []int, activeSeats []int) int {
    orderedSeats := activeSeats
    if len(orderedSeats) == 0 {
        orderedSeats = []int{0, 1, 2, 3}
    }

    sourceIndex := -1
    for index, seat := range orderedSeats {
        if seat == sourceSeat {
            sourceIndex = index
            break
        }
    }
    if sourceIndex == -1 {
        return -1
    }

    for offset := 1; offset < len(orderedSeats); offset++ {
        seat := orderedSeats[(sourceIndex+offset)%len(orderedSeats)]
        for _, candidate := range candidates {
            if candidate == seat {
                return seat
            }
        }
    }
    return -1
}
