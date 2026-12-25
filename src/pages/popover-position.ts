export type PopoverSide = "left" | "top" | "bottom" | "right" | "inline-start" | "inline-end"
type PhysicalSide = Exclude<PopoverSide, "inline-start" | "inline-end">
type Rect = { left: number; top: number; right: number; bottom: number }
type Size = { width: number; height: number }

export function positionPopover(
  anchor: Rect,
  panel: Size,
  boundary: Rect,
  requestedSide: PopoverSide,
  align: "start" | "center" | "end",
  rtl: boolean,
) {
  const side: PhysicalSide = requestedSide === "inline-start" ? (rtl ? "right" : "left")
    : requestedSide === "inline-end" ? (rtl ? "left" : "right") : requestedSide
  const opposite: Record<PhysicalSide, PhysicalSide> = { left: "right", right: "left", top: "bottom", bottom: "top" }
  const room = {
    left: anchor.left - boundary.left,
    right: boundary.right - anchor.right,
    top: anchor.top - boundary.top,
    bottom: boundary.bottom - anchor.bottom,
  }
  const gap = 4
  const horizontal = side === "top" || side === "bottom"
  const needed = (horizontal ? panel.height : panel.width) + gap
  const chosen = room[side] < needed && room[opposite[side]] > room[side] ? opposite[side] : side
  const crossStart = horizontal ? anchor.left : anchor.top
  const crossEnd = horizontal ? anchor.right : anchor.bottom
  const crossSize = horizontal ? panel.width : panel.height
  const crossAlign = horizontal && rtl ? (align === "start" ? "end" : align === "end" ? "start" : align) : align
  const cross = crossAlign === "start" ? crossStart : crossAlign === "end" ? crossEnd - crossSize : (crossStart + crossEnd - crossSize) / 2
  const clamp = (value: number, min: number, max: number) => Math.max(min, Math.min(value, Math.max(min, max)))
  const left = horizontal ? clamp(cross, boundary.left, boundary.right - panel.width)
    : clamp(chosen === "left" ? anchor.left - gap - panel.width : anchor.right + gap, boundary.left, boundary.right - panel.width)
  const top = horizontal ? clamp(chosen === "top" ? anchor.top - gap - panel.height : anchor.bottom + gap, boundary.top, boundary.bottom - panel.height)
    : clamp(cross, boundary.top, boundary.bottom - panel.height)
  return { left, top, side: chosen }
}
