// Run with: npm test
import assert from "node:assert/strict";
import { test } from "node:test";
import { changeView, comingNext, endedAt, hourOf, marksOf, minuteText, placeMarks, releaseNote, releaseShares, roundUp, sparkOf, view } from "../src/state.ts";

const none = "0001-01-01T00:00:00Z";
const start = Date.UTC(2027, 0, 1, 20, 0);
const at = (minutes, seconds = 0) => new Date(start + minutes * 60000 + seconds * 1000).toISOString();
const ms = (...a) => Date.parse(at(...a));
const count = (visits = 0, errors = 0) => ({ visits, errors });
const min = (m, more = {}) => ({ at: at(m), new: count(), old: count(), canary: count(), nobody: count(), features: {}, ...more });
const step = (name, status, from = 0, to = 1) => ({ name, status, started: at(from), finished: status === "running" ? none : at(to) });
const run = (status, steps, more = {}) => ({ id: "r", commit: "a".repeat(12), title: "", status, started: at(0), finished: status === "running" ? none : at(2, 2), steps, switched: [], ...more });
const canaryView = (share = 25, more = {}) => view({
  router: { canary: { commit: "a".repeat(12), port: 3, share, up: true, features: [{ name: "home", shared: false, visits: 86, errors: 1 }], ...more }, running: { new: { commit: "b".repeat(12), port: 1 }, old: { commit: "", port: 2 } }, new_up: true, old_up: true, features: [] },
  seconds_ago: 1, pins: [], history: [],
});

test("a missing minute is off, and a quiet one isn't", () => {
  const hour = hourOf([min(10, { new: count(5) }), min(11), min(13, { new: count(7) })], ms(14, 20));
  assert.equal(hour.length, 60);
  assert.equal(hour.at(-1).at, ms(13));
  assert.deepEqual(hour.slice(-4).map((c) => [c.new, c.off]), [[5, false], [0, false], [0, true], [7, false]]);
  assert.equal(hour[0].off, true);
  assert.ok(hourOf([], ms(14)).every((c) => c.off));
});

test("a minute that just ended may still be on its way", () => {
  const last = (asked) => { const c = hourOf([min(10)], asked).at(-1); return [c.at === ms(10), c.off]; };
  assert.deepEqual(last(ms(11, 30)), [true, false]);
  assert.deepEqual(last(ms(12, 5)), [true, false]); // 20:11 ended 5 seconds ago
  assert.deepEqual(last(ms(12, 15)), [false, true]);
  assert.equal(hourOf([min(20)], ms(12)).at(-1).at, ms(20)); // the hub's clock is ahead
});

test("visits nobody answered all failed", () => {
  const c = hourOf([min(1, { new: count(484, 16), old: count(217, 1), canary: count(9, 2), nobody: count(12, 0) })], ms(2, 30)).at(-1);
  assert.equal(c.failed, 31);
  assert.deepEqual(minuteText(c), [["Old", 217], ["New", 484], ["Canary", 9], ["No copy up", 12], ["Failed", 31]]);
  assert.deepEqual(minuteText(hourOf([min(1)], ms(2, 30)).at(-1)), [["Old", 0], ["New", 0], ["Failed", 0]]);
});

test("the axis uses round numbers, and so does its middle", () => {
  assert.deepEqual([0, 1, 3, 7, 11, 37, 51, 101, 484, 601, 3270].map((n) => roundUp(n)), [2, 2, 4, 8, 20, 40, 60, 200, 500, 800, 4000]);
  assert.equal(roundUp(1, 10), 10);
  for (let n = 0; n < 5000; n++) assert.ok(roundUp(n) >= n && Number.isInteger(roundUp(n) / 2), `${n}`);
});

test("each feature has its own scale", () => {
  const hour = hourOf([min(1, { features: { home: count(200), login: count(4, 1) } }), min(3, { features: { home: count(100, 50) } })], ms(4, 30));
  assert.deepEqual(sparkOf("home", hour).ticks.slice(-3), [{ off: false, fine: 100, failed: 0 }, { off: true, fine: 0, failed: 0 }, { off: false, fine: 25, failed: 25 }]);
  assert.deepEqual(sparkOf("login", hour).ticks.at(-3), { off: false, fine: 75, failed: 25 });
  assert.equal(sparkOf("home", hour).text, "300 visits in the last hour, 50 failed");
  assert.equal(sparkOf("constructor", hour).text, "0 visits in the last hour, 0 failed");
});

test("marks are releases, a canary that's going, and features that moved", () => {
  const moved = (action, m) => ({ feature: "scoring", action, reason: "x", at: at(m).slice(0, 19).replace("T", " ") });
  const marks = marksOf(
    [run("running", [step("Canary", "running", 9)]), run("shipped", [step("Canary", "passed"), step("Switch visitors", "passed", 1, 2)]), run("failed", [step("Canary", "failed")])],
    [moved("unpinned", 7), moved("pinned", 5)],
  );
  assert.deepEqual(marks.map((m) => `${m.kind} ${m.label}`), ["release Shipped aaaaaaa", "old scoring to Old", "new scoring to New", "release Canary"]);
  const hour = hourOf([min(5)], ms(10, 30), marks);
  assert.deepEqual(hour.find((c) => c.at === ms(5)).marks.map((m) => m.text), ["scoring moved to Old"]);
});

test("when labels would touch, the newer one stays", () => {
  const hour = hourOf([min(59)], ms(60, 30));
  const mark = (m, label) => ({ at: ms(m), kind: "release", label, text: label });
  const sides = (marks, width = 800) => placeMarks(marks, hour, width).map((m) => [m.column, m.side]);
  assert.deepEqual(sides([mark(19, "Shipped 71cbfb2")]), [[19, "right"]]);
  assert.deepEqual(sides([mark(58, "Canary")]), [[58, "left"]]); // no room on the right
  assert.deepEqual(sides([mark(20, "Shipped 1"), mark(21, "Shipped 2")]), [[20, "left"], [21, "right"]]);
  assert.deepEqual(sides([mark(0, "Shipped 1"), mark(1, "Shipped 2")]), [[0, undefined], [1, "right"]]);
  // A feature that went to Old and came right back: one label, and no other label's line under it.
  const back = placeMarks([mark(56, "scoring to Old"), mark(57, "scoring to New")], hour, 800);
  assert.deepEqual(back.map((m) => m.side), [undefined, "left"]);
  assert.equal(placeMarks([mark(0, "x")], hour, 600)[0].x, 0.5 / 60); // the middle of its bar
  assert.deepEqual(sides([mark(-5, "too old"), mark(60, "now")]), [[60, "left"]]); // the minute that's still going
});

const pr = (number, more = {}) => ({ number, title: "", branch: "", author: "", url: "", commit: "", merged_at: none, open: true, updated: at(0), lane: "standard", why: [], jobs: [], ...more });
const job = (stage, status) => ({ name: stage, stage, status, started: at(0), finished: at(1), url: "", steps: [] });
const next = (list, runs, v) => comingNext(list.map((c) => changeView(c, { github: { changes: list, seconds_ago: 1 }, runs }, v, {}))).map((n) => `${n.view.change.number} ${n.word}`);

test("coming next: ready to ship first, at most four, and nothing that's live or never will be", () => {
  const passed = [job("dev", "passed"), job("uat", "passed")];
  const merged = (n, c, more) => pr(n, { merged: c.repeat(40), merged_at: at(n), open: false, jobs: passed, ...more });
  const words = [
    [pr(1, { jobs: [job("dev", "running")] }), "1 In DEV"], [pr(1, { jobs: [job("dev", "passed"), job("uat", "running")] }), "1 In UAT"],
    [pr(1, { jobs: [job("dev", "failed")] }), "1 DEV failed"], [pr(1, { jobs: [job("dev", "passed"), job("uat", "stopped")] }), "1 UAT stopped"],
    [pr(1, { jobs: passed }), "1 Ready to merge"], [pr(1), "1 Waiting for DEV"],
  ];
  for (const [c, want] of words) assert.deepEqual(next([c], []), [want]);
  assert.deepEqual(next([pr(1), pr(2), merged(9, "c"), pr(4), pr(5)], []), ["9 Ready to ship", "1 Waiting for DEV", "2 Waiting for DEV", "4 Waiting for DEV"]);
  assert.deepEqual(next([pr(1, { open: false }), merged(2, "c", { lane: "no-ship" }), merged(3, "a")], [run("shipped", [step("Switch visitors", "passed")])]), []);
  assert.deepEqual(next([merged(3, "a")], undefined), []); // without runs nobody knows
  assert.deepEqual(next([merged(3, "a")], [run("failed", [step("Build", "failed")])]), ["3 Failed in PROD"]);
  assert.deepEqual(next([merged(3, "a")], [run("running", [step("Canary", "running")])], canaryView()), ["3 Canary"]);
});

test("how a run ended, and where", () => {
  assert.equal(endedAt(run("shipped", [step("Build", "passed")])), "Shipped");
  assert.equal(endedAt(run("failed", [step("Build", "passed"), step("Canary", "failed")])), "Failed at Canary");
  assert.equal(endedAt(run("blocked", [step("Ask GitHub", "failed")])), "Blocked at Ask GitHub");
  assert.equal(endedAt(run("stopped", [step("Build", "running")])), "Stopped at Build");
  assert.equal(endedAt(run("running", [step("Build", "running")])), "Running at Build");
  assert.equal(endedAt(run("running", [])), "Running");
});

test("the latest release's bars", () => {
  const bars = (r, v) => releaseShares(r, v)?.map((s) => s.at).join(" ");
  const live = step("Switch visitors", "passed");
  assert.equal(bars(run("shipped", [step("Build", "passed"), live])), undefined); // from before canaries
  assert.equal(bars(run("shipped", [step("Canary", "passed"), live])), "done done done done");
  assert.equal(bars(run("running", [step("Canary", "running")]), canaryView()), "done now next next");
  assert.equal(bars(run("running", [step("Canary", "running")])), undefined);
  assert.equal(bars(run("running", [step("Canary", "passed"), step("Switch visitors", "running")])), "done done done now");
  assert.equal(bars(run("failed", [step("Canary", "passed"), step("Switch visitors", "failed")])), "done done done next");
  assert.equal(bars(run("failed", [step("Canary", "failed")]), canaryView()), undefined); // nobody wrote down how far it got
});

test("the line under the latest release", () => {
  const now = ms(43, 2);
  assert.equal(releaseNote(run("shipped", []), undefined, now), "Took 2m 2s, 41m ago");
  assert.equal(releaseNote(run("failed", [step("Build", "failed")]), undefined, now), "Failed at Build, 41m ago");
  assert.equal(releaseNote(run("running", [step("Canary", "running")]), canaryView(), now), "86 visits at 25%, 1 failed");
  assert.equal(releaseNote(run("running", [step("Build", "running")]), undefined, ms(1, 5)), "Running at Build, 1m 5s so far");
});
