// Run with: npm test
import assert from "node:assert/strict";
import { test } from "node:test";
import { clean, findAll, firstStep, movedText } from "../src/output.ts";
import { took } from "../src/state.ts";
import { duration, stamp } from "../src/time.ts";

const run = (status, ...steps) => ({ status, steps: steps.map((s, i) => ({ name: `step ${i}`, status: s })) });

test("the failed step opens first, then the running one, then the last", () => {
  assert.equal(firstStep(run("failed", "passed", "failed")), 1);
  assert.equal(firstStep(run("running", "passed", "running")), 1);
  assert.equal(firstStep(run("shipped", "passed", "passed", "passed")), 2);
  assert.equal(firstStep(run("stopped", "passed", "running")), 1);
  assert.equal(firstStep(run("running")), -1);
});

test("terminal codes are dropped and the text stays", () => {
  assert.equal(clean("\x1b[31mred\x1b[0m\r\nnext\x1b[2K\rlast <b>"), "red\nnext\nlast <b>");
  assert.equal(clean("\x1b]0;title\x07ok"), "ok");
});

test("search ignores case and treats everything as plain text", () => {
  assert.deepEqual(findAll("Error: a.b ERROR", "error"), [[0, 5], [11, 16]]);
  assert.deepEqual(findAll("a.b axb (", "a.b"), [[0, 3]]);
  assert.deepEqual(findAll("a (", "("), [[2, 3]]);
  assert.deepEqual(findAll("abc", ""), []);
  assert.equal(findAll("e".repeat(9000), "e").length, 5000);
});

test("a feature that moved twice is counted once", () => {
  assert.equal(movedText([{ feature: "a" }, { feature: "a" }]), "a moved to Old");
  assert.equal(movedText([{ feature: "a" }, { feature: "b" }]), "2 features moved to Old");
});

test("how long a run took", () => {
  const r = { status: "shipped", started: "2026-12-30T15:16:51.5Z", finished: "2026-12-30T15:17:12.2Z" };
  assert.equal(took(r, r), 21);
  assert.equal(duration(125), "2m 5s");
  const now = new Date(2026, 11, 30, 12, 0);
  assert.equal(stamp(new Date(2026, 11, 30, 9, 5), now), "09:05");
  assert.match(stamp(new Date(2026, 11, 29, 9, 5), now), /29.* 09:05$/);
});
