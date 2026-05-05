package runtime

import "testing"

func TestRegistryReturnsSameRuntimeForSameRoomCode(t *testing.T) {
    registry := NewRegistry()
    first := registry.GetOrCreate("824613")
    second := registry.GetOrCreate("824613")
    if first != second {
        t.Fatal("expected same runtime instance")
    }
}
