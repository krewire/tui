import { describe, it } from "node:test";
import assert from "node:assert/strict";
import { createTuiApp } from "./index.ts";

describe("krewire-tui (TS)", () => {
  it("runs info command using @krewire/tui and @krewire/tui-term", async () => {
    const out: string[] = [];
    const app = createTuiApp((line) => out.push(line));
    const code = await app.run(["info"]);
    assert.equal(code, 0);
    assert.deepEqual(out, ["krewire-tui ready"]);

    const demoCode = await app.run(["demo"]);
    assert.equal(demoCode, 0);
    assert.ok(out.some((l) => l.includes("Prompt Suite")));
    assert.ok(out.some((l) => l.includes("100%")));
  });
});
