// Run with: npm test
import assert from "node:assert/strict";
import { test } from "node:test";
import { activity, alerts, copyOf, inOrder, reason, runWord, stepStatus, took, view } from "../src/state.ts";
import { clock, hubTime, short } from "../src/time.ts";

const f = (name, more = {}) => ({ name, shared: false, visits: 10, errors: 0, ...more });
const pin = (feature, why = "auto: 24 of 24 visits failed") => ({ feature, action: "pinned", reason: why, at: "2026-12-30 00:26:53" });
const make = ({ newUp = true, oldUp = true, pins = [], features = [f("home"), f("scoring")], age = 1, commit = "abcdef123456", canary } = {}) => ({
  router: { canary, running: { new: { commit, port: 3005 }, old: { commit: "000000000000", port: 3002 } }, new_up: newUp, old_up: oldUp, features },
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

const trial = (more = {}) => ({ commit: "c91d07ae52b4", port: 3003, share: 25, up: true, features: [f("home", { visits: 33 }), f("scoring", { visits: 29, errors: 29 })], ...more });
const percents = (v) => [...(v.canary ? [v.canary.share] : []), ...v.copies.map((c) => c.percent)];

test("no canary", () => {
  const v = view(make({ features: [f("home", { visits: 30 })] }));
  assert.equal(v.canary, undefined);
  assert.equal(v.features[0].canary, undefined);
  assert.deepEqual(percents(v), [100, 0]);
  assert.deepEqual(percents(view(make({ features: [] }))), [undefined, undefined]);
});

test("the percentages add up to 100", () => {
  for (const share of [undefined, 5, 25, 50, 99]) {
    for (let onNew = 0; onNew <= 40; onNew++) {
      for (const onOld of [1, 3, 7, 200]) {
        const o = make({ canary: share && trial({ share }), pins: [pin("scoring")], features: [f("home", { visits: onNew }), f("scoring", { visits: onOld })] });
        const v = view(o);
        const all = percents(v);
        assert.equal(all.reduce((a, b) => a + b), 100, `${share} ${onNew} ${onOld}: ${all}`);
        assert.ok(all.every((p) => p >= 0), `${all}`);
        const parts = v.copies[0].part + v.copies[1].part + (share ?? 0) / 100;
        assert.ok(Math.abs(parts - 1) < 1e-9, `${parts}`);
      }
    }
  }
});

test("the canary's visits stay out of the visits per minute", () => {
  const v = view(make({ canary: trial() }));
  assert.deepEqual([v.visits, v.canary.visits, v.canary.errors], [20, 62, 29]);
  assert.deepEqual(v.copies.map((c) => c.visits), [20, 0]);
});

test("a canary that's down gets nobody", () => {
  const v = view(make({ canary: trial({ up: false }) }));
  assert.equal(v.canary.health, "down");
  assert.deepEqual(percents(v), [0, 100, 0]);
  assert.equal(view(make({ canary: trial(), age: 11 })).canary.health, "unknown");
});

test("the canary column", () => {
  const cell = (visits, errors, more) => view(make({ canary: trial({ features: [f("home", { visits, errors })] }), ...more })).features[0].canary;
  assert.deepEqual(cell(29, 29), { text: "29 of 29", bad: true });
  assert.deepEqual(cell(33, 0), { text: "0 of 33", bad: false });
  assert.deepEqual(cell(0, 0), { text: "–", bad: false });
  assert.equal(cell(2, 2).bad, false); // too few errors
  assert.equal(cell(30, 3).bad, true); // exactly 10%
  assert.equal(cell(31, 3).bad, false); // under 10%
  assert.equal(view(make({ canary: trial({ features: [] }) })).features[0].canary.text, "–");
  // On old by a pin, even with visits from before it. When New is down, the router still sends people to the canary.
  assert.deepEqual(cell(29, 29, { pins: [pin("home")] }), { text: "stays on old", bad: false });
  assert.equal(cell(29, 0, { newUp: false }).text, "0 of 29");
});

test("other has a row only during a canary, and only with visits", () => {
  const other = (visits, errors, more) => view(make({ canary: trial({ features: [f("home"), f("other", { visits, errors })] }), ...more }));
  assert.equal(view(make()).other, undefined);
  assert.equal(view(make({ canary: trial() })).other, undefined);
  assert.equal(other(0, 0).other, undefined);
  assert.deepEqual(other(11, 0).other, { text: "0 of 11", bad: false });
  const v = other(11, 9);
  assert.deepEqual(v.other, { text: "9 of 11", bad: true });
  assert.deepEqual(v.features.map((x) => x.name), ["home", "scoring"]); // it isn't counted as a feature
  assert.equal(v.canary.visits, 21);
  // A real feature with that name already has a row.
  const real = other(11, 9, { features: [f("other")] });
  assert.equal(real.other, undefined);
  assert.equal(real.features[0].canary.text, "9 of 11");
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
