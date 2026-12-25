import assert from "node:assert/strict"
import { test } from "node:test"
import { positionPopover } from "../src/pages/popover-position.ts"

const boundary = { left: 0, top: 0, right: 300, bottom: 200 }
const panel = { width: 120, height: 80 }

test("flips vertically and shifts into the preview", () => {
  const anchor = { left: 260, right: 290, top: 150, bottom: 180 }
  assert.deepEqual(positionPopover(anchor, panel, boundary, "bottom", "start", false), { left: 180, top: 66, side: "top" })
})

test("flips horizontally and shifts vertically", () => {
  const anchor = { left: 10, right: 40, top: 160, bottom: 190 }
  assert.deepEqual(positionPopover(anchor, panel, boundary, "left", "center", false), { left: 44, top: 120, side: "right" })
})

test("logical sides and alignment follow direction", () => {
  const anchor = { left: 130, right: 170, top: 80, bottom: 110 }
  assert.equal(positionPopover(anchor, panel, boundary, "inline-start", "center", false).side, "left")
  assert.equal(positionPopover(anchor, panel, boundary, "inline-start", "center", true).side, "right")
  assert.equal(positionPopover(anchor, panel, boundary, "bottom", "start", true).left, 50)
})

test("uses the larger side when neither side has enough room", () => {
  const anchor = { left: 130, right: 170, top: 80, bottom: 110 }
  const result = positionPopover(anchor, { width: 120, height: 160 }, boundary, "top", "center", false)
  assert.equal(result.side, "bottom")
  assert.equal(result.top, 40)
})
