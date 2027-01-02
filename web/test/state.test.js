// Run with: npm test
import assert from "node:assert/strict";
import { test } from "node:test";
import { activity, alerts, copyOf, headline, inOrder, otherAlerts, runWord, spotOf, stepStatus, took, view } from "../src/state.ts";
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
  assert.deepEqual(cell(29, 29), { text: "29 of 29 failed", bad: true });
  assert.deepEqual(cell(33, 0), { text: "0 of 33 failed", bad: false });
  assert.deepEqual(cell(0, 0), { text: "No visits yet", bad: false });
  assert.equal(cell(2, 2).bad, false); // too few errors
  assert.equal(cell(30, 3).bad, true); // exactly 10%
  assert.equal(cell(31, 3).bad, false); // under 10%
  assert.equal(view(make({ canary: trial({ features: [] }) })).features[0].canary.text, "No visits yet");
  // On old by a pin, even with visits from before it. When New is down, the router still sends people to the canary.
  assert.deepEqual(cell(29, 29, { pins: [pin("home")] }), { text: "stays on Old", bad: false });
  assert.equal(cell(29, 0, { newUp: false }).text, "0 of 29 failed");
});

test("other has a row only during a canary, and only with visits", () => {
  const other = (visits, errors, more) => view(make({ canary: trial({ features: [f("home"), f("other", { visits, errors })] }), ...more }));
  assert.equal(view(make()).other, undefined);
  assert.equal(view(make({ canary: trial() })).other, undefined);
  assert.equal(other(0, 0).other, undefined);
  assert.deepEqual(other(11, 0).other, { text: "0 of 11 failed", bad: false });
  const v = other(11, 9);
  assert.deepEqual(v.other, { text: "9 of 11 failed", bad: true });
  assert.deepEqual(v.features.map((x) => x.name), ["home", "scoring"]); // it isn't counted as a feature
  assert.equal(v.canary.visits, 21);
  // A real feature with that name already has a row.
  const real = other(11, 9, { features: [f("other")] });
  assert.equal(real.other, undefined);
  assert.equal(real.features[0].canary.text, "9 of 11 failed");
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
  assert.deepEqual(say({ pins: [pin("scoring")] }), ["- scoring is on Old. 24 of 24 visits failed on New."]);
  assert.deepEqual(say({ pins: [pin("scoring", "a test")] }), ["- scoring is on Old. Pinned: a test."]);
  assert.deepEqual(say({ pins: [pin("scoring"), pin("home")] }), ["- 2 features are on Old. home, scoring"]);
  assert.deepEqual(say({ newUp: false }), ["! New is down. Every feature is on Old."]);
  assert.deepEqual(say({ oldUp: false }), ["! Old is down. Nothing to fall back to."]);
  assert.deepEqual(say({ oldUp: false, pins: [pin("scoring")] }), ["! Old is down. Can't load: scoring"]);
  assert.deepEqual(say({ newUp: false, oldUp: false }), ["! New and Old are down. No feature can load."]);
  assert.deepEqual(say({ features: [f("home", { switching: true, visits: 24, errors: 24 })] }), ["! home is failing on New. 24 of 24 visits failed. Trying Old."]);
  assert.deepEqual(say({ features: [f("home", { switching: true, visits: 0 })] }), ["! home is failing on New. Trying Old."]);
  assert.deepEqual(say({ pins: [pin("scoring")], features: [f("home", { trouble: "31 of 40 visits failed" }), f("scoring")] }).length, 2);
  assert.equal(say({ features: "abcdef".split("").map((n) => f(n, { trouble: "x" })) }).length, 1);
});

test("the title says the first thing that's true", () => {
  const title = (o, ...rest) => { const t = headline(view(make(o), ...rest), "gametime"); return t.note ? `${t.text} | ${t.note}` : t.text; };
  const canary = trial();
  const bad = f("login", { trouble: "31 of 40 visits failed. It's shared, so Theseus won't switch it" });
  const moving = f("scoring", { switching: true });
  const everything = { canary, pins: [pin("home")], features: [f("home"), bad, moving] };
  assert.equal(title({ ...everything, newUp: false, oldUp: false, age: 180 }), "The router went quiet 3m ago");
  assert.equal(title({ ...everything, newUp: false, oldUp: false }), "Nobody can open gametime | No feature can load.");
  assert.equal(title({ newUp: false, oldUp: false, commit: "unknown" }).slice(0, 24), "Nobody can open gametime");
  assert.equal(title({ ...everything, newUp: false }), "login needs you | 31 of 40 visits failed. It's shared, so Theseus won't switch it.");
  assert.equal(title({ features: [bad, f("home", { trouble: "x" })] }).split(" | ")[0], "login and home need you");
  assert.equal(title({ features: "abc".split("").map((n) => f(n, { trouble: "x" })) }), "3 features need you | a, b and c.");
  assert.equal(title({ canary, newUp: false }), "New is down. Everyone is on Old");
  assert.equal(title({ canary, features: [f("home"), moving], pins: [pin("home")] }), "25% of visitors are trying a new release");
  assert.equal(title({ canary: trial({ up: false }) }), "The canary is down, so nobody is sent to it");
  assert.equal(title({ features: [f("home"), f("games"), moving], pins: [pin("home")] }), "Trying scoring on Old");
  assert.equal(title({ pins: [pin("scoring")] }), "scoring is on Old. Everything else is on New");
  const four = "abcd".split("").map((n) => f(n));
  assert.equal(title({ features: four, pins: [pin("a"), pin("b")] }), "a and b are on Old. Everything else is on New");
  assert.equal(title({ features: four, pins: [pin("a"), pin("b"), pin("c")] }), "3 features are on Old");
  assert.equal(title({ features: four, pins: "abcd".split("").map((n) => pin(n)) }), "Everything is on Old");
  assert.equal(title(), "Everything is on New");
});

test("an alert doesn't repeat the title", () => {
  const left = (o) => { const v = view(make(o)); return otherAlerts(v, headline(v, "x")).map((a) => a.title); };
  assert.deepEqual(left({ pins: [pin("scoring")] }), []);
  assert.deepEqual(left({ age: 60 }), []);
  assert.deepEqual(left({ oldUp: false, pins: [pin("scoring")] }), ["Old is down."]);
  assert.deepEqual(left({ canary: trial(), pins: [pin("scoring")] }), ["scoring is on Old."]);
  assert.deepEqual(left({ newUp: false, features: [f("login", { trouble: "x" })] }), ["New is down."]);
});

test("when the hub isn't answering, the title says so, and how old the last answer is", () => {
  const v = view(make({ age: 3, pins: [pin("scoring")] }), [], 75, true);
  const title = headline(v, "gametime");
  assert.deepEqual([title.text, title.note], ["The hub isn't answering", "Last answer 1m ago"]); // not the router's age
  assert.deepEqual(otherAlerts(v, title), []);
});

test("features that need a person come first, then those that aren't on New, then the busiest", () => {
  const trouble = "x";
  const v = view(make({
    pins: [pin("b"), pin("z"), pin("t")],
    features: [f("a"), f("b"), f("c", { trouble, visits: 1 }), f("d", { visits: 99 }), f("t", { trouble, visits: 5 }), f("z", { visits: 11 })],
  }));
  assert.deepEqual(inOrder(v.features).map((x) => x.name), ["t", "c", "z", "b", "d", "a"]);
});

test("it never says 0% when something failed", () => {
  const rate = (visits, errors) => { const v = view(make({ features: [f("home", { visits, errors })] })); return spotOf(v.features[0], "new", v).rate; };
  assert.equal(rate(1000, 0), "0% failing");
  for (const [visits, errors] of [[1000, 1], [1000, 9], [1000000, 1], [101, 1]]) assert.equal(rate(visits, errors), "<1% failing", `${errors} of ${visits}`);
  assert.equal(rate(100, 1), "1% failing");
});

test("what a feature has in each column", () => {
  const now = Date.parse("2026-12-30T00:30:53Z");
  const spots = (o) => { const v = view(make({ features: [f("home")], ...o })); return ["old", "new", "canary"].map((c) => spotOf(v.features[0], c, v, now)); };
  const plank = { kind: "plank", visits: "10/min", rate: "0% failing", failing: false };
  const empty = { kind: "empty" };
  assert.deepEqual(spots(), [empty, plank, empty]);
  assert.deepEqual(spots({ pins: [pin("home")] }), [plank, { kind: "left", text: "24 of 24 visits failed, 4m ago", moved: true }, empty]);
  assert.deepEqual(spots({ pins: [pin("home", "a test")] })[1].text, "a test, 4m ago");
  assert.deepEqual(spots({ newUp: false }), [plank, { kind: "left", text: "New is down", moved: true }, empty]);
  assert.deepEqual(spots({ features: [f("home", { switching: true })] })[0], { kind: "trying", text: "Trying it here", bad: false });
  assert.deepEqual(spots({ canary: trial() })[2], { kind: "trying", text: "0 of 33 failed", bad: false });
  assert.deepEqual(spots({ canary: trial(), pins: [pin("home")] })[2], { kind: "left", text: "stays on Old", moved: false });
  assert.deepEqual(spots({ oldUp: false, pins: [pin("home")] })[0], { ...plank, rate: "can't load", failing: true });
  assert.deepEqual(spots({ features: [f("home", { visits: 0 })] })[1], { ...plank, visits: "No visits", rate: "" });
  const rate = (visits, errors) => { const s = spots({ features: [f("home", { visits, errors })] })[1]; return [s.rate, s.failing]; };
  assert.deepEqual(rate(1000, 110), ["11% failing", true]);
  assert.deepEqual(rate(1000, 109), ["10% failing", false]);
  assert.deepEqual(rate(1000, 1), ["<1% failing", false]);
});

test("activity mixes switches and live ships, newest first", () => {
  const list = activity([pin("scoring")], [
    ship("bbbbbbbbbbbb", "2026-12-30T00:30:00Z"),
    ship("cccccccccccc", "2026-12-30T00:35:00Z", { status: "failed", steps: [] }),
    ship("aaaaaaaaaaaa", "2026-12-30T00:20:00.123456Z"),
  ]);
  assert.deepEqual(list.map((h) => h.title), ["Shipped bbbbbbb", "scoring moved to Old", "Shipped aaaaaaa"]);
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
