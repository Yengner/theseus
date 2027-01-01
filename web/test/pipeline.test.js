// Run with: npm test
import assert from "node:assert/strict";
import { test } from "node:test";
import { changeView, checksOf, laneGate, mergeGate, newestFirst, pipelineWait, prodOf, sourceOf, view, whyOf } from "../src/state.ts";

const none = "0001-01-01T00:00:00Z";
const at = (s) => new Date(Date.UTC(2027, 0, 1, 20, 0, s)).toISOString();
const now = Date.parse(at(100));
const sha = (c) => c.repeat(40);
const job = (status, more = {}) => ({ name: "check", stage: "dev", status, started: at(0), finished: status === "running" ? none : at(10), url: "u", steps: [], ...more });
const pr = (number, more = {}) => ({ number, title: `t${number}`, branch: "b", author: "a", url: "u", commit: sha("f"), merged_at: none, open: true, updated: at(number), lane: "careful", why: [], jobs: [], ...more });
const merged = (number, c, more = {}) => pr(number, { merged: sha(c), merged_at: at(number), open: false, ...more });
const step = (name, status, from = 0, to = 1) => ({ name, status, started: at(from), finished: status === "running" ? none : at(to) });
const run = (c, status, steps, more = {}) => ({ id: `run-${c}-${status}`, commit: c.repeat(12), title: "", status, started: at(50), finished: status === "running" ? none : at(60), steps, switched: [], ...more });
const shipped = (c, to = 60, more) => run(c, "shipped", [step("Switch visitors", "passed", to - 1, to)], more);
const overview = (commit, { canary, newUp = true, age = 1 } = {}) => ({
  router: { canary, running: { new: { commit, port: 1 }, old: { commit: "0".repeat(12), port: 2 } }, new_up: newUp, old_up: true, features: [] }, seconds_ago: age, pins: [], history: [],
});
const see = (...args) => view(overview(...args));
const say = (e) => [e.state, e.word, e.note];
const env = (state) => ({ state, word: "", jobs: [], steps: [] });

test("DEV and UAT: failed, then running, then waiting, then skipped, then passed", () => {
  const cases = [
    [["passed", "running", "failed", "waiting"], "failed", "Failed"],
    [["passed", "stopped", "running"], "failed", "Stopped"],
    [["stopped", "failed"], "failed", "Failed"],
    [["passed", "running", "waiting"], "running", "Running"],
    [["passed", "waiting", "skipped"], "waiting", "Not yet"],
    [[], "waiting", "Not yet"],
    [["skipped", "skipped"], "skipped", "Skipped"],
    [["passed", "skipped"], "passed", "Passed"],
  ];
  for (const [statuses, state, word] of cases) {
    const e = checksOf(statuses.map((s) => job(s)), "dev", now);
    assert.deepEqual([e.state, e.word], [state, word], statuses.join());
  }
  // Each environment only looks at its own jobs.
  const both = [job("passed"), job("failed", { stage: "uat" })];
  assert.deepEqual([checksOf(both, "dev").state, checksOf(both, "uat").state], ["passed", "failed"]);
  assert.equal(checksOf([], "uat").note, "No checks from GitHub.");
});

test("the time goes from the first start to the last finish", () => {
  const time = (jobs, ...rest) => checksOf(jobs, "dev", ...(rest.length ? rest : [now])).seconds;
  assert.equal(time([job("passed", { started: at(0), finished: at(30) }), job("passed", { started: at(5), finished: at(40) })]), 40);
  assert.equal(time([job("passed"), job("running", { started: at(20) })]), 100); // still counting
  assert.equal(time([job("passed"), job("running")], undefined), undefined); // the answer is old, so nobody knows
  assert.equal(time([job("passed"), job("skipped", { started: at(90), finished: at(90) })]), 10);
  assert.equal(time([job("waiting", { started: none, finished: none })]), undefined);
  assert.equal(time([job("passed", { started: none })]), undefined);
});

test("a waiting or skipped step has no time", () => {
  const steps = [step("a", "passed", 0, 9), step("b", "skipped", 9, 9), { name: "c", status: "waiting", started: none, finished: none }, step("d", "running", 90)];
  assert.deepEqual(checksOf([job("running", { steps })], "dev", now).jobs[0].steps.map((s) => s.seconds), [9, undefined, undefined, 10]);
});

test("PROD: not merged, and closed without merging", () => {
  assert.deepEqual(say(prodOf(pr(1), [], [], undefined)), ["waiting", "Not yet", "Nothing ships until this is merged."]);
  assert.deepEqual(say(prodOf(pr(1, { open: false }), [], [], undefined)), ["waiting", "Not yet", "Closed without merging."]);
});

test("PROD: no-ship has nothing to ship", () => {
  const c = merged(1, "a", { lane: "no-ship" });
  assert.deepEqual(say(prodOf(c, [c], [], undefined)), ["skipped", "Skipped", "Nothing to ship."]);
});

test("PROD: ready to ship, but only when we know there's no run", () => {
  const c = merged(1, "a");
  assert.deepEqual(say(prodOf(c, [c], [shipped("b")], undefined)), ["ready", "Ready to ship", "Run theseus ship."]);
  assert.deepEqual(say(prodOf(c, [c], undefined, undefined)), ["unknown", "Not known", "Can't load runs."]);
  // A run without a commit matches nothing.
  assert.equal(prodOf(c, [c], [{ ...shipped("a"), commit: "" }], undefined).state, "ready");
});

test("PROD: shipped with a newer change", () => {
  const [one, two, three] = [merged(1, "a"), merged(2, "b"), merged(3, "c")];
  const all = [three, two, one];
  const e = prodOf(one, all, [shipped("c", 90), shipped("b", 60)], undefined);
  assert.deepEqual([...say(e), e.run], ["passed", "Shipped", "Shipped with #2.", "run-b-shipped"]);
  assert.equal(prodOf(three, all, [shipped("b")], undefined).state, "ready"); // an older one doesn't bring it along
  assert.equal(prodOf(one, all, [run("b", "failed", [])], undefined).state, "ready"); // it has to go live
  // Its own try failed, but the next one took it along.
  assert.equal(prodOf(one, all, [shipped("b"), run("a", "failed", [])], undefined).note, "Shipped with #2.");
});

test("PROD: a run that's going says its step, or the canary's share", () => {
  const c = merged(1, "a");
  const going = (steps, v) => prodOf(c, [c], [run("a", "running", steps)], v, now);
  const build = going([step("Ask GitHub", "passed"), step("Build", "running", 60)]);
  assert.deepEqual([build.state, build.word, build.seconds, build.steps[1].seconds, build.run], ["running", "Build", 50, 40, "run-a-running"]);
  assert.equal(going([]).word, "Starting");

  const canary = (share, more) => ({ commit: "a".repeat(12), port: 3, share, up: true, features: [], ...more });
  const onCanary = (c, more) => going([step("Canary", "running", 60)], see("b".repeat(12), { canary: c, ...more }));
  for (const [share, want] of [[5, "now next next next"], [25, "done now next next"], [50, "done done now next"], [100, "done done done now"]]) {
    const e = onCanary(canary(share));
    assert.deepEqual([e.state, e.word], ["canary", "Canary"]);
    assert.deepEqual(e.shares.map((s) => s.percent), [5, 25, 50, 100]);
    assert.equal(e.shares.map((s) => s.at).join(" "), want);
  }
  // No share, rather than one we can't be sure of.
  for (const e of [onCanary(undefined), onCanary(canary(25, { up: false })), onCanary(canary(25), { age: 60 }), onCanary(canary(25, { commit: "c".repeat(12) })), going([step("Canary", "running")])]) {
    assert.deepEqual([e.state, e.shares], ["canary", undefined]);
  }
});

test("PROD: live, or replaced by a newer one", () => {
  const c = merged(1, "a");
  const prod = (v) => say(prodOf(c, [c], [shipped("a")], v));
  assert.deepEqual(prod(see("a".repeat(12))), ["passed", "Live", undefined]);
  assert.deepEqual(prod(see("b".repeat(12))), ["passed", "Shipped", undefined]);
  // Live is only for what we know.
  assert.match(prod(undefined)[2], /may not be live/);
  assert.match(prod(see("a".repeat(12), { age: 60 }))[2], /may not be live/);
  assert.deepEqual(prod(see("a".repeat(12), { newUp: false })), ["passed", "Shipped", "New is down, so nobody is on it."]);
});

test("PROD: failed, blocked and stopped, with the step marked", () => {
  const c = merged(1, "a");
  for (const [status, word, last, marked] of [["failed", "Failed", "failed", "failed"], ["blocked", "Blocked", "failed", "failed"], ["stopped", "Stopped", "running", "stopped"]]) {
    const e = prodOf(c, [c], [run("a", status, [step("Ask GitHub", "passed"), step("Build", last)]), shipped("a")], undefined, now);
    assert.deepEqual([e.state, e.word, e.steps[1].status], ["failed", word, marked]); // and the newest run counts
  }
});

test("the lane gate", () => {
  const gate = (...a) => { const g = laneGate(...a); return [g.state, `${g.title}, ${g.text}`]; };
  assert.deepEqual(gate("careful", env("passed"), env("running")), ["open", "Careful, needs UAT"]);
  assert.deepEqual(gate("standard", env("running"), env("waiting")), ["wait", "Standard, needs UAT"]);
  assert.deepEqual(gate("quick", env("passed"), env("skipped")), ["skip", "Quick, skips UAT"]);
  assert.deepEqual(gate("no-ship", env("passed"), env("skipped")), ["skip", "No-ship, skips UAT"]);
  assert.deepEqual(gate("careful", env("failed"), env("skipped")), ["shut", "Careful, needs UAT"]); // failed wins
  assert.deepEqual(gate(undefined, env("passed"), env("waiting")), ["open", "No lane yet, "]);
});

test("the merge gate", () => {
  const gate = (c, dev, uat) => { const g = mergeGate(c, env(dev), env(uat)); return [g.state, `${g.title}, ${g.text}`]; };
  assert.deepEqual(gate(pr(1), "running", "waiting"), ["wait", "Merge, waiting for DEV"]);
  assert.deepEqual(gate(pr(1), "waiting", "waiting"), ["wait", "Merge, waiting for DEV"]);
  assert.deepEqual(gate(pr(1), "passed", "running"), ["wait", "Merge, waiting for UAT"]);
  assert.deepEqual(gate(pr(1), "passed", "failed"), ["shut", "Merge, UAT is red"]);
  assert.deepEqual(gate(pr(1), "failed", "skipped"), ["shut", "Merge, DEV is red"]);
  assert.deepEqual(gate(pr(1), "passed", "passed"), ["you", "Merge, ready for you"]);
  assert.deepEqual(gate(pr(1), "passed", "skipped"), ["you", "Merge, ready for you"]);
  assert.deepEqual(gate(pr(1, { open: false }), "passed", "passed"), ["shut", "Closed, not merged"]);
  const [state, text] = gate(merged(1, "a"), "failed", "failed");
  assert.equal(state, "open");
  assert.match(text, /^Merged, .*\d\d:\d\d$/);
});

test("the red and the yellow message", () => {
  const back = "Can we still go back to the last one?";
  const event = { feature: "scoring", action: "pinned", reason: "auto: 24 of 24 visits failed", at: "2027-01-01 20:09:00" };
  const c = merged(1, "a", { jobs: [job("failed", { stage: "uat", steps: [step(back, "failed")] })] });
  const data = { github: { changes: [c], seconds_ago: 1 }, runs: [shipped("a", 60, { switched: [event] })] };
  const v = changeView(c, data, undefined, {});
  assert.equal(v.noWayBack, true);
  assert.equal(v.wentBack.length, 1);
  assert.match(v.wentBack[0], /^scoring went back to the last version at .*\d\d:09\. 24 of 24 visits failed\.$/);
  const fine = merged(1, "a", { jobs: [job("failed", { stage: "uat", steps: [step(back, "passed"), step("other", "failed")] })] });
  const w = changeView(fine, { ...data, runs: [shipped("a")] }, undefined, {});
  assert.deepEqual([w.noWayBack, w.wentBack], [false, []]);
});

test("why UAT was skipped", () => {
  const note = (lane, dev) => { const c = pr(1, { lane, jobs: [job(dev), job("skipped", { stage: "uat" })] }); return changeView(c, { github: { changes: [c], seconds_ago: 1 } }, undefined, {}).uat.note; };
  assert.equal(note("quick", "passed"), "Quick changes touch one feature, so they skip UAT.");
  assert.equal(note("no-ship", "passed"), "Nothing that runs changed.");
  assert.equal(note("careful", "failed"), "DEV didn't pass, so UAT didn't run.");
  assert.equal(note(undefined, "passed"), "UAT didn't run.");
});

test("a line of why", () => {
  assert.deepEqual(whyOf("careful   listed as careful  worker/schema.sql"), { lane: "careful", reason: "listed as careful", file: "worker/schema.sql" });
  assert.deepEqual(whyOf("careful   Lane: careful, because it deletes old games"), { lane: "careful", reason: "Lane: careful, because it deletes old games", file: "" });
});

test("newest first, and how often to ask", () => {
  assert.deepEqual(newestFirst([pr(1), pr(3), pr(2), pr(4, { updated: none })]).map((c) => c.number), [3, 2, 1, 4]);
  const data = (c, runs = []) => ({ github: { changes: [c], seconds_ago: 1 }, runs });
  assert.equal(pipelineWait(), 10000);
  assert.equal(pipelineWait(data(pr(1, { jobs: [job("passed")] }))), 10000);
  assert.equal(pipelineWait(data(pr(1, { jobs: [job("running")] }))), 3000);
  assert.equal(pipelineWait(data(pr(1), [run("a", "running", [])])), 3000);
});

test("how old GitHub's answer is", () => {
  const changes = [pr(1)];
  assert.deepEqual(sourceOf({ changes, seconds_ago: 8 }, 2, now), { old: false });
  const problem = { changes, seconds_ago: 8, problem: "Couldn't ask GitHub. Try: gh auth status" };
  const unknown = sourceOf(problem, 2, now);
  assert.equal(unknown.old, true);
  assert.deepEqual([unknown.alert.title, unknown.alert.text, unknown.alert.ago], ["Couldn't ask GitHub. Try: gh auth status.", "This list is older than the last try,", 10]);
  assert.match(sourceOf(problem, 2, now, now - 60000).alert.text, /^This list is from \d\d:\d\d\. Last try,$/);
  assert.equal(sourceOf({ changes, seconds_ago: 500 }, 0, now).alert.title, "Theseus stopped asking GitHub.");
});
