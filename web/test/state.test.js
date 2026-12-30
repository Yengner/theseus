// Run with: npm test
import assert from "node:assert/strict";
import { test } from "node:test";
import { activity, alerts, copyOf, inOrder, reason, runWord, stepStatus, took, view } from "../src/state.ts";
import { clock, hubTime, short } from "../src/time.ts";

const f = (name, more = {}) => ({ name, shared: false, visits: 10, errors: 0, ...more });
const pin = (feature, why = "auto: 24 of 24 visits failed") => ({ feature, action: "pinned", reason: why, at: "2026-12-30 00:26:53" });
const make = ({ newUp = true, oldUp = true, pins = [], features = [f("home"), f("scoring")], age = 1, commit = "abcdef123456" } = {}) => ({
  router: { running: { new: { commit, port: 3005 }, old: { commit: "000000000000", port: 3002 } }, new_up: newUp, old_up: oldUp, features },
  seconds_ago: age, pins, history: [],
});
const none = "0001-01-01T00:00:00Z";
const step = (name, status, started, finished) => ({ name, status, started, finished });
const ship = (commit, finished, more = {}) => ({
  id: commit, commit, title: `title of ${commit}`, status: "shipped", started: finished, finished, switched: [],
  steps: [step("Switch visitors", "passed", finished, finished)], ...more,
});
const say = (o, ...rest) => alerts(view(make(o), ...rest)).map((a) => `${a.bad ? "!" : "-"} ${a.title} ${a.text}`);

test("a feature uses old when pinned, or when only old is up", () => {
  const cases = [
    [true, true, false, "new"], [true, false, false, "new"], [false, true, false, "old"], [false, false, false, "new"],
    [true, true, true, "old"], [true, false, true, "old"], [false, true, true, "old"], [false, false, true, "old"],
  ];
  for (const [newUp, oldUp, pinned, want] of cases) {
    assert.equal(copyOf("scoring", make({ newUp, oldUp, pins: pinned ? [pin("scoring")] : [] })), want, `${newUp} ${oldUp} ${pinned}`);
  }
});

test("each copy's visits are added up from its features", () => {
  const v = view(make({ pins: [pin("scoring")], features: [f("home", { visits: 30 }), f("games", { visits: 5 }), f("scoring", { visits: 7 })] }));
  assert.deepEqual(v.copies.map((c) => c.visits), [35, 7]);
  assert.equal(v.visits, 42);
});

test("a copy's title and age come from the run that shipped it, or are left out", () => {
  const at = "2026-12-30T15:17:06Z";
  const [fresh, old] = view(make(), [ship("abcdef123456", at)]).copies;
  assert.equal(fresh.title, "title of abcdef123456");
  assert.equal(fresh.liveAt.toISOString(), "2026-12-30T15:17:06.000Z");
  assert.deepEqual([old.title, old.liveAt], [undefined, undefined]);
  // A try that failed says nothing about when the commit went live.
  assert.equal(view(make(), [ship("abcdef123456", at, { status: "failed", steps: [] })]).copies[0].liveAt, undefined);
});

test("health is unknown when the router or the hub goes quiet", () => {
  for (const v of [view(make({ age: 11 })), view(make({ age: 5 }), [], 6), view(make(), [], 0, true)]) {
    assert.deepEqual(v.copies.map((c) => c.health), ["unknown", "unknown"]);
    assert.equal(alerts(v).length, 1);
  }
  assert.equal(view(make({ age: 10 })).stale, false);
  assert.match(say({}, [], 0, true)[0], /^! Hub is not answering/);
  assert.match(say({ age: 99 })[0], /^! Router is not reporting/);
});

test("alerts", () => {
  assert.deepEqual(say(), []);
  assert.deepEqual(say({ pins: [pin("scoring")] }), ["- scoring is on old. 24 of 24 visits failed on new. Old is healthy."]);
  assert.deepEqual(say({ pins: [pin("scoring", "a test")] }), ["- scoring is on old. Pinned: a test. Old is healthy."]);
  assert.deepEqual(say({ pins: [pin("scoring"), pin("home")] }), ["- 2 features are on old. home, scoring"]);
  assert.deepEqual(say({ newUp: false }), ["! New is down. Every feature is on old."]);
  assert.deepEqual(say({ oldUp: false }), ["! Old is down. Nothing to fall back to."]);
  assert.deepEqual(say({ oldUp: false, pins: [pin("scoring")] }), ["! Old is down. Can't load: scoring"]);
  assert.deepEqual(say({ newUp: false, oldUp: false }), ["! New and old are down. No feature can load."]);
  assert.deepEqual(say({ features: [f("home", { switching: true, visits: 24, errors: 24 })] }), ["! home is failing on new. 24 of 24 visits failed. Trying old."]);
  assert.deepEqual(say({ features: [f("home", { switching: true, visits: 0 })] }), ["! home is failing on new. Trying old."]);
  assert.deepEqual(say({ pins: [pin("scoring")], features: [f("home", { trouble: "31 of 40 visits failed" }), f("scoring")] }).length, 2);
  assert.equal(say({ features: "abcdef".split("").map((n) => f(n, { trouble: "x" })) }).length, 1);
});

test("the reason column", () => {
  const why = (o) => { const v = view(make(o)); return v.features.map((x) => reason(x, v)); };
  assert.deepEqual(why({ pins: [pin("scoring")] }), ["", "24 of 24 visits failed on new"]);
  assert.deepEqual(why({ newUp: false }), ["New is down", "New is down"]);
  assert.deepEqual(why({ oldUp: false, pins: [pin("scoring")] }), ["", "Old is down. 24 of 24 visits failed on new"]);
});

test("trouble sorts first, then old, then errors, then visits", () => {
  const v = view(make({ pins: [pin("b")], features: [f("a"), f("b"), f("c", { trouble: "x" }), f("d", { visits: 99 }), f("e", { errors: 1 })] }));
  assert.deepEqual(inOrder(v.features).map((x) => x.name), ["c", "b", "e", "d", "a"]);
});

test("activity mixes switches and live ships, newest first", () => {
  const list = activity([pin("scoring")], [
    ship("bbbbbbbbbbbb", "2026-12-30T00:30:00Z"),
    ship("cccccccccccc", "2026-12-30T00:35:00Z", { status: "failed", steps: [] }),
    ship("aaaaaaaaaaaa", "2026-12-30T00:20:00.123456Z"),
  ]);
  assert.deepEqual(list.map((h) => h.title), ["Shipped bbbbbbb", "scoring moved to old", "Shipped aaaaaaa"]);
});

test("runs and steps", () => {
  const going = { status: "running" }, dead = { status: "stopped" };
  const s = step("Build", "running", "2026-12-30T00:00:00Z", none);
  assert.equal(stepStatus(s, going), "running");
  assert.equal(stepStatus(s, dead), "stopped");
  assert.equal(took(s, going, Date.parse("2026-12-30T00:00:07Z")), 7);
  assert.equal(took(s, dead), undefined);
  assert.equal(runWord({ status: "blocked" }), "Blocked");
  assert.equal(runWord({ status: "something new" }), "something new");
});

test("times", () => {
  assert.equal(hubTime("2026-12-30 00:26:53").toISOString(), "2026-12-30T00:26:53.000Z");
  assert.deepEqual([1, 61, 54625, 200000].map(short), ["1s", "1m", "15h", "2d"]);
  const now = new Date(2026, 11, 30, 12, 0);
  assert.equal(clock(new Date(2026, 11, 30, 9, 5), now), "09:05");
  assert.match(clock(new Date(2026, 11, 29, 9, 5), now), /29/);
});
