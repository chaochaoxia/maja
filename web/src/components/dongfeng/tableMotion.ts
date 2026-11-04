export type MotionPlan = {
  discardTile: string | null
  dealDraw: boolean
}

function diffTiles(before: string[], after: string[]) {
  const rest = [...after]
  const removed: string[] = []
  for (const tile of before) {
    const index = rest.indexOf(tile)
    if (index === -1) {
      removed.push(tile)
    } else {
      rest.splice(index, 1)
    }
  }
  return { removed, added: rest }
}

function discardGrown(before: string[], after: string[]) {
  if (after.length !== before.length + 1) {
    return null
  }
  for (let index = 0; index < before.length; index += 1) {
    if (before[index] !== after[index]) {
      return null
    }
  }
  return after[after.length - 1]
}

export function planTableMotion(input: {
  previousHand: string[]
  previousDiscards: string[]
  nextHand: string[]
  nextDiscards: string[]
  nextLatestDraw: string
  acting: boolean
}): MotionPlan {
  if (input.previousHand.length === 0) {
    return { discardTile: null, dealDraw: false }
  }
  const { removed, added } = diffTiles(input.previousHand, input.nextHand)
  const discarded = discardGrown(input.previousDiscards, input.nextDiscards)
  const smallChange = removed.length <= 1 && added.length <= 1
  const discardTile = smallChange && removed.length === 1 && discarded === removed[0] ? removed[0] : null
  const dealDraw = added.length === 1 && added[0] === input.nextLatestDraw && input.acting && input.nextLatestDraw !== '' && removed.length <= 1
  return { discardTile, dealDraw }
}
