export function tileSortWeight(tile: string, wildcardTile?: string): [number, number] {
  if (wildcardTile && tile === wildcardTile) {
    return [-1, 0]
  }
  if (tile.length === 2 && tile[1] === '万') {
    return [0, Number(tile[0])]
  }
  if (tile.length === 2 && tile[1] === '筒') {
    return [1, Number(tile[0])]
  }
  if (tile.length === 2 && tile[1] === '条') {
    return [2, Number(tile[0])]
  }
  const honorOrder: Record<string, number> = { 东: 0, 南: 1, 西: 2, 北: 3, 中: 4, 发: 5, 白: 6 }
  if (tile in honorOrder) {
    return [3, honorOrder[tile]]
  }
  return [4, 0]
}

export function sortTiles(tiles: string[], wildcardTile?: string) {
  return [...tiles].sort((left, right) => {
    const [leftGroup, leftValue] = tileSortWeight(left, wildcardTile)
    const [rightGroup, rightValue] = tileSortWeight(right, wildcardTile)
    return leftGroup - rightGroup || leftValue - rightValue
  })
}

export function sortDisplayTiles(
  handTiles: string[],
  latestDraw?: string,
  keepLatestDrawSeparate?: boolean,
  wildcardTile?: string,
): string[] {
  const tiles = [...handTiles]
  if (!keepLatestDrawSeparate || !latestDraw) {
    return sortTiles(tiles, wildcardTile)
  }

  const latestDrawIndex = tiles.lastIndexOf(latestDraw)
  if (latestDrawIndex === -1) {
    return sortTiles(handTiles, wildcardTile)
  }

  const latestDrawTile = tiles.splice(latestDrawIndex, 1)[0]
  const sortedTiles = sortTiles(tiles, wildcardTile)
  sortedTiles.push(latestDrawTile)
  return sortedTiles
}
