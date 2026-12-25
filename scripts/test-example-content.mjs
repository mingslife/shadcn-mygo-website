import assert from "node:assert/strict"
import { readFileSync } from "node:fs"

const file = process.argv[2]
if (!file) throw new Error("Usage: node scripts/test-example-content.mjs <sources.json>")
const sources = JSON.parse(readFileSync(file, "utf8"))
for (const [id, source] of Object.entries(sources)) {
  assert.ok(source.startsWith("package example\n"), `${id}: missing package declaration`)
  assert.ok(!source.includes("github.com/mingslife/shadcn-mygo-website/catalog/"), `${id}: catalog dependency`)
  assert.ok(!source.includes("//go:embed"), `${id}: external embedded asset`)
}
for (const [id, required, unrelated] of [
  ["field/input", "Password", "Compute Environment"],
  ["field/textarea", "Feedback", "Price Range"],
  ["empty/outline", "Cloud Storage Empty", "No Team Members"],
  ["button/outline", "Outline", "func Destructive("],
  ["alert/basic", "func Basic(", "func Destructive("],
]) {
  const source = sources[id]
  assert.equal(typeof source, "string", `${id}: missing source`)
  assert.ok(source.includes(required), `${id}: missing ${required}`)
  assert.ok(!source.includes(unrelated), `${id}: contains unrelated ${unrelated}`)
}
assert.ok(!/\bfeedback\b/.test(sources["field/input"]), "field/input: unrelated feedback state")
assert.ok(!/\busername\b/.test(sources["field/textarea"]), "field/textarea: unrelated username state")
assert.ok(!/\bbasicOpen\b/.test(sources["alert-dialog/demo"]), "alert-dialog/demo: unrelated basic state")
assert.ok(!/\bsizeIndex\b/.test(sources["carousel/demo"]), "carousel/demo: unrelated size state")
const totalBytes = Object.values(sources).reduce((sum, source) => sum + Buffer.byteLength(source), 0)
console.log(`Checked ${Object.keys(sources).length} example sources (${(totalBytes / 1024 / 1024).toFixed(1)} MiB).`)
