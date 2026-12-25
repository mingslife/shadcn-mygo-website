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
  ["hover-card/demo", "func Demo(", "func Sides("],
  ["hover-card/sides", "func Sides(", "func RTL("],
  ["hover-card/rtl", "func RTL(", "func Demo("],
  ["input/demo", "demoKey", "formName"],
  ["input/basic", "basicText", "invalidText"],
  ["input-group/demo", "demoQuery", "endPassword"],
  ["input-group/inline-end", "endPassword", "demoQuery"],
  ["input-otp/demo", "demoCode", "formCode"],
  ["input-otp/form", "formCode", "demoCode"],
  ["item/demo", "func Demo(", "func Header("],
  ["item/header", "func Header(", "func Demo("],
  ["kbd/demo", "func Demo(", "func Tooltip("],
  ["kbd/tooltip", "func Tooltip(", "func Demo("],
  ["label/demo", "Accept terms and conditions", "rtlAccept"],
  ["label/rtl", "قبول الشروط والأحكام", "var accept"],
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
for (const group of [
  [
    [["empty/demo", "empty/rtl"], "No Projects Yet"],
    [["empty/outline"], "Cloud Storage Empty"],
    [["empty/background"], "No Notifications"],
    [["empty/avatar"], "User Offline"],
    [["empty/avatar-group"], "No Team Members"],
    [["empty/input-group"], "404 - Not Found"],
  ],
  [
    [["field/demo", "field/rtl"], "Payment Method"],
    [["field/input"], "Choose a unique username for your account."],
    [["field/textarea"], "Share your thoughts about our service."],
    [["field/select"], "Select your department or area of work."],
    [["field/slider"], "Set your budget range"],
    [["field/fieldset"], "Address Information"],
    [["field/checkbox"], "Show these items on the desktop"],
    [["field/radio"], "Subscription Plan"],
    [["field/switch"], "Multi-factor authentication"],
    [["field/choice-card"], "Compute Environment"],
    [["field/group"], "Get notified when ChatGPT"],
    [["field/responsive"], "Fill in your profile information."],
  ],
]) {
  for (const [ids, own] of group) {
    for (const id of ids) {
      assert.ok(sources[id]?.includes(own), `${id}: missing own example content`)
      for (const [, other] of group) {
        if (other !== own) assert.ok(!sources[id].includes(other), `${id}: contains another example's ${other}`)
      }
    }
  }
}
for (const id of ["empty/demo", "field/demo"]) {
  assert.ok(!/[\u0590-\u08ff]/u.test(sources[id]), `${id}: contains RTL-only text`)
}
for (const name of ["maxleiterPNG", "evilrabbitPNG"]) {
  assert.ok(!sources["empty/avatar"].includes(name), `empty/avatar: includes ${name}`)
}
for (const [ids, unwanted] of [
  [["attachment/demo"], ["withActions", "OpenURL"]],
  [["attachment/group"], ["desk-reference.jpg", "office-reference.jpg", "deskJPG", "officeJPG"]],
  [["chart/example", "chart/example-grid", "chart/example-axis", "chart/example-tooltip"], ["ChartLegend"]],
  [["card/rtl"], ["Login to your account", "התחבר לחשבון שלך"]],
  [["combobox/popup"], ["North America", "South America"]],
  [["command/basic"], ["Profile", "Billing"]],
  [["command/shortcuts"], ["Suggestions", "Search Emoji", "Calculator"]],
  [["command/scrollable"], ["Suggestions", "Search Emoji"]],
  [["dialog/scrollable-content"], ["DialogFooter"]],
]) {
  for (const id of ids) {
    assert.equal(typeof sources[id], "string", `${id}: missing source`)
    for (const text of unwanted) {
      assert.ok(!sources[id].includes(text), `${id}: unrelated ${text}`)
    }
  }
}
const totalBytes = Object.values(sources).reduce((sum, source) => sum + Buffer.byteLength(source), 0)
console.log(`Checked ${Object.keys(sources).length} example sources (${(totalBytes / 1024 / 1024).toFixed(1)} MiB).`)
