import assert from "node:assert/strict"
import { resolveExampleSource } from "../src/lib/example-source.ts"

const examples = { "field/input": "input only", "button-group/demo": "group only", "hover-card/sides": "sides only" }
assert.equal(resolveExampleSource("Field", "field/input", "whole file", examples), "input only")
assert.equal(resolveExampleSource("Button", "button-group/demo", "whole file", examples), "group only")
assert.equal(resolveExampleSource("Hover Card", "hover-card/sides", "whole file", examples), "sides only")
assert.equal(resolveExampleSource("Field", "field/missing", "whole file", examples), undefined)
assert.equal(resolveExampleSource("Label", "field/input", "original", examples), "input only")
assert.equal(resolveExampleSource("Progress", "field/input", "original", examples), "input only")
assert.equal(resolveExampleSource("Radio Group", "field/input", "original", examples), "input only")
assert.equal(resolveExampleSource("Sheet", "field/input", "original", examples), "input only")
assert.equal(resolveExampleSource("Table", "field/input", "original", examples), "input only")
assert.equal(resolveExampleSource("Typography", "typography/lead", "original", { "typography/lead": "lead only" }), "lead only")
assert.equal(resolveExampleSource("Unaudited", "field/input", "original", examples), "original")
assert.equal(resolveExampleSource("Field", undefined, "original", examples), "original")
assert.equal(resolveExampleSource("Direction", "direction/demo", undefined, { "direction/demo": "code" }), undefined)
