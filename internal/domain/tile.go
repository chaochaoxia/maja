package domain

type Tile string

type HandState struct {
    ConcealedTiles []Tile
    Melds          [][]Tile
    DiscardedTiles []Tile
    Ting           bool
    LatestDraw     Tile
}
