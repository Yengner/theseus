// Turns the hub's JSON into what the page shows. No React in here, so it's easy to test.

import type { Canary, Change, Changes, Feature, Job, JobStep, Minute, Overview, PipelineData, Run, Step, SwitchEvent } from "./api.ts";
import { duration, hubTime, isUnset, short, stamp } from "./time.ts";

export type CopyId = "new" | "old";
export type Health = "up" | "down" | "unknown";

export interface Cell {
  text: string;
  bad: boolean;
}

export interface FeatureView extends Feature {
  copy: CopyId;
  pin?: SwitchEvent;
  moving: boolean; // Theseus is trying it on old
  broken: boolean; // its copy is down, so its pages can't load
  canary?: Cell; // how it does on the canary, while there is one
}

/** Copy is the New or Old column. The canary has its own type, because its visits mean something else. */
export interface Copy {
  id: CopyId;
  name: string;
  commit: string; // "" when the hub wasn't told
  port: number;
  health: Health;
  visits: number; // last minute
  percent?: number; // its share of visitors, rounded so that all columns add up to 100. Missing without visits
  title?: string; // these two come from the run that shipped it, if the hub still has it
  liveAt?: Date;
}

export interface CanaryCopy {
  commit: string;
  title?: string; // from its run
  port: number;
  health: Health;
  share: number; // percent of visitors who get it
  visits: number; // since the share last changed, so never add these to a copy's visits
  errors: number;
}

export interface View {
  hubLost: boolean;
  hubAge: number; // seconds since the hub answered
  stale: boolean; // too old to trust
  routerAge: number; // seconds since the router reported
  canary?: CanaryCopy; // only while a release is in canary
  other?: Cell; // the canary's visits to paths that belong to no feature. They can stop a release too
  copies: Copy[];
  features: FeatureView[];
  visits: number;
}

const staleAfter = 10; // seconds, the same limit theseus ship uses

/** copyOf is the router's rule for who answers a feature, and whose visits it counts. */
export function copyOf(feature: string, o: Overview): CopyId {
  if (o.pins.some((p) => p.feature === feature)) return "old";
  return !o.router.new_up && o.router.old_up ? "old" : "new";
}

/** waited is how many seconds ago the hub sent o. hubLost means it has stopped answering. */
export function view(o: Overview, runs: Run[] = [], waited = 0, hubLost = false): View {
  const { router } = o;
  const routerAge = o.seconds_ago + waited;
  const stale = hubLost || routerAge > staleAfter;
  const up = { new: router.new_up, old: router.old_up };

  const canary = router.canary && canaryCopy(router.canary, stale, runs);
  const features = router.features.map((f): FeatureView => {
    const copy = copyOf(f.name, o);
    return {
      ...f,
      copy,
      pin: o.pins.find((p) => p.feature === f.name),
      moving: !!f.switching && copy === "new" && up.old,
      broken: !stale && !up[copy],
      canary: router.canary && onCanary(f.name, o, router.canary),
    };
  });

  const visitsOf = (id: CopyId) => features.reduce((sum, f) => sum + (f.copy === id ? f.visits : 0), 0);
  const visits = visitsOf("new") + visitsOf("old");
  const rest = 100 - (canary?.share ?? 0); // what the canary leaves for the other two
  const newPercent = visits ? Math.round((visitsOf("new") / visits) * rest) : 0;

  const copies = (["new", "old"] as const).map((id): Copy => {
    const { commit, port } = router.running[id];
    const ship = runs.find((r) => r.commit === commit && liveAt(r));
    return {
      id,
      name: id === "new" ? "New" : "Old",
      commit: commit === "unknown" ? "" : commit,
      port,
      health: stale ? "unknown" : up[id] ? "up" : "down",
      visits: visitsOf(id),
      percent: visits ? (id === "new" ? newPercent : rest - newPercent) : undefined,
      title: ship?.title,
      liveAt: ship && liveAt(ship),
    };
  });

  // The router's name for everything outside theseus.yaml. Someone may have a real feature called that.
  const listed = features.some((f) => f.name === "other");
  const other = listed ? undefined : router.canary?.features.find((f) => f.name === "other" && f.visits > 0);

  return { hubLost, hubAge: waited, stale, routerAge, canary, other: other && failedOf(other), copies, features, visits };
}

function canaryCopy(c: Canary, stale: boolean, runs: Run[]): CanaryCopy {
  return {
    commit: c.commit,
    title: runs.find((r) => r.commit === c.commit)?.title,
    port: c.port,
    health: stale ? "unknown" : c.up ? "up" : "down",
    share: c.up ? c.share : 0, // the router sends nobody to a canary that's down
    visits: c.features.reduce((sum, f) => sum + f.visits, 0),
    errors: c.features.reduce((sum, f) => sum + f.errors, 0),
  };
}

/** onCanary is a feature's cell in the Canary column. */
function onCanary(name: string, o: Overview, canary: Canary): Cell {
  // Only a pin keeps a feature off the canary. When New is down, the others are on old and still go to it.
  if (o.pins.some((p) => p.feature === name)) return { text: "stays on Old", bad: false };
  const f = canary.features.find((f) => f.name === name);
  return f?.visits ? failedOf(f) : { text: "No visits yet", bad: false };
}

/** failedOf is bad at the same limits theseus ship uses to stop a release. */
function failedOf(f: Feature): Cell {
  return { text: `${f.errors.toLocaleString()} of ${f.visits.toLocaleString()} failed`, bad: f.errors >= 3 && errorRate(f) >= 0.1 };
}

/** liveAt is when visitors moved to a run's copy, a little before the run ends. */
export function liveAt(run: Run): Date | undefined {
  const step = run.steps.find((s) => s.name === "Switch visitors");
  if (step?.status === "passed" && !isUnset(step.finished)) return hubTime(step.finished);
  return run.status === "shipped" && !isUnset(run.finished) ? hubTime(run.finished) : undefined;
}

/** pinReason tells Theseus's own switches from a person's pin. */
function pinReason(reason: string): { auto: boolean; text: string } {
  return reason.startsWith("auto: ")
    ? { auto: true, text: reason.slice("auto: ".length) }
    : { auto: false, text: `Pinned: ${reason}` };
}

const pinnedBecause = (pin: SwitchEvent) => {
  const { auto, text } = pinReason(pin.reason);
  return auto ? `${text} on New` : text;
};

const failed = (f: Feature) => `${f.errors.toLocaleString()} of ${f.visits.toLocaleString()} visits failed`;

/** Topic is what the board's title is about, so the same thing isn't said again in an alert. */
type Topic = "hub" | "router" | "nobody" | "trouble" | "new down" | "old down" | "canary" | "switching" | "on old" | "calm";

export interface Alert {
  topic?: Topic;
  bad: boolean; // false: worth knowing, but visitors are fine
  title: string;
  text: string;
  ago?: number; // seconds. Kept apart, so a screen reader doesn't read every tick
}

const maxOfOneKind = 3; // more than this share one alert

/** alerts lists what's wrong, worst first. */
export function alerts(v: View): Alert[] {
  if (v.hubLost) return [{ topic: "hub", bad: true, title: "Hub is not answering.", text: "Last router report", ago: v.routerAge }];
  if (v.stale) return [{ topic: "router", bad: true, title: "Router is not reporting.", text: "Last report", ago: v.routerAge }];

  const list: Alert[] = [];
  const names = (fs: FeatureView[]) => fs.map((f) => f.name).join(", ");
  const newUp = isUp(v, "new");
  const oldUp = isUp(v, "old");
  const pinned = v.features.filter((f) => f.pin);

  if (!newUp && !oldUp) return [{ topic: "nobody", bad: true, title: "New and Old are down.", text: nobodyBecause(v) }];
  if (!newUp) list.push({ topic: "new down", bad: true, title: "New is down.", text: "Every feature is on Old." });
  if (!oldUp) list.push({ topic: "old down", bad: true, title: "Old is down.", text: pinned.length ? `Can't load: ${names(pinned)}` : "Nothing to fall back to." });

  const trouble = v.features.filter((f) => f.trouble);
  if (trouble.length > maxOfOneKind) list.push({ topic: "trouble", bad: true, title: `${trouble.length} features need a person.`, text: names(trouble) });
  else for (const f of trouble) list.push({ topic: "trouble", bad: true, title: `${f.name} needs a person.`, text: sentence(f.trouble!) });

  const moving = v.features.filter((f) => f.moving && !f.trouble);
  if (moving.length > maxOfOneKind) list.push({ topic: "switching", bad: true, title: `${moving.length} features are failing on New.`, text: `Trying Old: ${names(moving)}` });
  else for (const f of moving) list.push({ topic: "switching", bad: true, title: `${f.name} is failing on New.`, text: `${f.errors ? `${failed(f)}. ` : ""}Trying Old.` });

  // With a copy down, the alerts above already cover these.
  const onOld = newUp && oldUp ? pinned.filter((f) => !f.trouble) : [];
  if (onOld.length === 1) list.push({ topic: "on old", bad: false, title: `${onOld[0]!.name} is on Old.`, text: sentence(pinnedBecause(onOld[0]!.pin!)) });
  else if (onOld.length) list.push({ topic: "on old", bad: false, title: `${onOld.length} features are on Old.`, text: names(onOld) });
  return list;
}

const isUp = (v: View, id: CopyId) => v.copies.some((c) => c.id === id && c.health === "up");

const nobodyBecause = (v: View) => (v.copies.some((c) => c.commit) ? "No feature can load." : "Nothing has been shipped.");

// ---- The board: a column for each version, a row for each feature ----

export interface Headline {
  topic: Topic;
  text: string;
  note?: string; // what a person has to know, in red
}

const and = (names: string[]) => (names.length < 2 ? names.join("") : `${names.slice(0, -1).join(", ")} and ${names.at(-1)}`);

/** headline says what's going on. The first thing that's true wins. */
export function headline(v: View, app: string): Headline {
  if (v.hubLost) return { topic: "hub", text: "The hub isn't answering", note: `Last answer ${short(v.hubAge)} ago` };
  if (v.stale) return { topic: "router", text: `The router went quiet ${short(v.routerAge)} ago` };

  const newUp = isUp(v, "new");
  if (!newUp && !isUp(v, "old")) return { topic: "nobody", text: `Nobody can open ${app}`, note: nobodyBecause(v) };

  const trouble = v.features.filter((f) => f.trouble);
  if (trouble.length) {
    const few = trouble.length <= 2;
    return {
      topic: "trouble",
      text: few ? `${and(trouble.map((f) => f.name))} ${trouble.length === 1 ? "needs" : "need"} you` : `${trouble.length} features need you`,
      note: trouble.length === 1 ? sentence(trouble[0]!.trouble!) : few ? trouble.map((f) => `${f.name}: ${sentence(f.trouble!)}`).join(" ") : sentence(and(trouble.map((f) => f.name))),
    };
  }
  if (!newUp) return { topic: "new down", text: "New is down. Everyone is on Old" };
  if (v.canary) return { topic: "canary", text: v.canary.health === "down" ? "The canary is down, so nobody is sent to it" : `${v.canary.share}% of visitors are trying a new release` };

  const moving = v.features.filter((f) => f.moving);
  if (moving.length) return { topic: "switching", text: moving.length > 2 ? `Trying ${moving.length} features on Old` : `Trying ${and(moving.map((f) => f.name))} on Old` };

  const onOld = v.features.filter((f) => f.copy === "old");
  if (onOld.length && onOld.length === v.features.length) return { topic: "on old", text: "Everything is on Old" };
  if (onOld.length > 2) return { topic: "on old", text: `${onOld.length} features are on Old` };
  if (onOld.length) return { topic: "on old", text: `${and(onOld.map((f) => f.name))} ${onOld.length === 1 ? "is" : "are"} on Old. Everything else is on New` };
  return { topic: "calm", text: v.features.length ? "Everything is on New" : "No features reported" };
}

/** otherAlerts leaves out what the title already says. */
export const otherAlerts = (v: View, title: Headline) => alerts(v).filter((a) => a.topic !== title.topic);

export const errorRate = (f: Feature) => (f.visits ? f.errors / f.visits : 0);

const highErrors = 0.11; // where the router starts to step in

/** inOrder puts features that need a person first, then those that aren't on New, then the busiest. */
export function inOrder(features: FeatureView[]): FeatureView[] {
  const rank = (f: FeatureView) => (f.trouble ? 0 : f.copy === "old" ? 1 : 2);
  return features.toSorted((a, b) => rank(a) - rank(b) || b.visits - a.visits || a.name.localeCompare(b.name));
}

/** Spot is what a row has in one column. */
export type Spot =
  | { kind: "plank"; visits: string; rate: string; failing: boolean } // this version serves the feature
  | { kind: "trying"; text: string; bad: boolean } // it's only being tried here
  | { kind: "left"; text: string; moved: boolean } // why it isn't here
  | { kind: "empty" };

export function spotOf(f: FeatureView, column: CopyId | "canary", v: View, now = Date.now()): Spot {
  if (column === "canary") {
    if (!f.canary) return { kind: "empty" };
    return f.pin ? { kind: "left", text: f.canary.text, moved: false } : { kind: "trying", ...f.canary };
  }
  if (column === f.copy) {
    const rate = errorRate(f);
    // Rounded down, so the number reaches 11% exactly when it turns red.
    const percent = rate > 0 && rate < 0.01 ? "<1%" : `${Math.floor(rate * 100)}%`;
    return {
      kind: "plank", visits: f.visits ? `${f.visits.toLocaleString()}/min` : "No visits",
      rate: f.broken ? "can't load" : f.visits ? `${percent} failing` : "", failing: f.broken || rate >= highErrors,
    };
  }
  if (column === "old") return f.moving ? { kind: "trying", text: "Trying it here", bad: false } : { kind: "empty" };
  if (f.pin) {
    const text = f.pin.reason.replace(/^auto: /, "");
    return { kind: "left", text: `${text}, ${short((now - hubTime(f.pin.at).getTime()) / 1000)} ago`, moved: true };
  }
  return v.stale ? { kind: "empty" } : { kind: "left", text: "New is down", moved: true };
}

const runWords: Record<string, string> = { running: "Running", shipped: "Shipped", blocked: "Blocked", failed: "Failed", stopped: "Stopped" };

export const runWord = (run: Pick<Run, "status">) => runWords[run.status] ?? run.status;

/** stepStatus: a step can't still be running once its run is over. */
export const stepStatus = (s: Step, run: Run) => (s.status === "running" && run.status !== "running" ? "stopped" : s.status);

/** marks go with a word, never alone. */
export const marks: Record<string, string> = { passed: "✓", shipped: "✓", failed: "✕", blocked: "✕", stopped: "–", running: "●", waiting: "○", skipped: "–" };

/** took is the length of a run or a step in seconds, or undefined when nobody wrote down its end. */
export function took(s: Pick<Step, "started" | "finished">, run: Pick<Run, "status">, now = Date.now()): number | undefined {
  if (isUnset(s.finished) && run.status !== "running") return undefined;
  const end = isUnset(s.finished) ? now : hubTime(s.finished).getTime();
  return Math.max(0, Math.round((end - hubTime(s.started).getTime()) / 1000));
}

export interface Happening {
  key: string;
  at: Date;
  to: CopyId; // where visitors went
  title: string;
  text: string;
}

export const shortCommit = (commit: string) => commit.slice(0, 7);

/** activity mixes feature switches with ships that went live, newest first. */
export function activity(events: SwitchEvent[], runs: Run[]): Happening[] {
  const switches = events.map((e, i): Happening => ({
    key: `${e.at} ${e.feature} ${e.action} ${events.length - i}`,
    at: hubTime(e.at),
    to: e.action === "pinned" ? "old" : "new",
    title: e.action === "pinned" ? `${e.feature} moved to Old` : `${e.feature} back on New`,
    text: e.action === "pinned" ? pinReason(e.reason).text : e.reason,
  }));
  const ships = runs.flatMap((r): Happening[] => {
    const at = liveAt(r);
    return at ? [{ key: r.id, at, to: "new", title: `Shipped ${shortCommit(r.commit)}`, text: r.title }] : [];
  });
  return [...switches, ...ships].sort((a, b) => b.at.getTime() - a.at.getTime()).slice(0, 20);
}

// ---- Pipeline: each pull request on its way through DEV, UAT and PROD ----

export type EnvState = "passed" | "failed" | "running" | "waiting" | "skipped" | "canary" | "ready" | "unknown";

export interface Line {
  name: string;
  status: string;
  seconds?: number;
}

export interface JobView extends Line {
  url: string;
  steps: Line[];
}

export interface Env {
  state: EnvState;
  word: string;
  seconds?: number;
  note?: string;
  jobs: JobView[]; // DEV and UAT
  steps: Line[]; // PROD
  shares?: Share[]; // only while we know how many visitors have it
  run?: string; // the ID of the run that PROD shows
}

export interface Gate {
  state: "open" | "shut" | "skip" | "you" | "wait"; // you: a person has to act
  title: string;
  text: string;
}

export interface Why {
  lane: string;
  reason: string;
  file: string;
}

export interface ChangeView {
  change: Change;
  dev: Env;
  uat: Env;
  prod: Env;
  laneGate: Gate;
  mergeGate: Gate;
  noWayBack: boolean; // the last version can't run on this change's database
  wentBack: string[]; // features that left for old after it shipped
  why: Why[];
}

const jobWords: Record<string, string> = { passed: "Passed", failed: "Failed", running: "Running", waiting: "Not yet", skipped: "Skipped", stopped: "Stopped" };

export const jobWord = (status: string) => jobWords[status] ?? status;

/** lasted is a length in seconds. Without an end it counts up to now, and without now nobody knows. */
function lasted(started: string, finished: string, now?: number): number | undefined {
  const end = isUnset(finished) ? now : hubTime(finished).getTime();
  if (isUnset(started) || end === undefined) return undefined;
  return Math.max(0, Math.round((end - hubTime(started).getTime()) / 1000));
}

/** lineOf gives a time only to what ran. GitHub also puts times on what it skipped. */
function lineOf(s: JobStep, now?: number): Line {
  const ran = s.status !== "waiting" && s.status !== "skipped";
  return { name: s.name, status: s.status, seconds: ran ? lasted(s.started, s.finished, s.status === "running" ? now : undefined) : undefined };
}

/** checksOf is DEV or UAT. now is missing when GitHub's answer is too old to count on. */
export function checksOf(all: Job[], stage: string, now?: number): Env {
  const jobs = all.filter((j) => j.stage === stage);
  const any = (...statuses: string[]) => jobs.some((j) => statuses.includes(j.status));
  const env = (state: EnvState, word = jobWord(state)): Env => ({
    state, word, seconds: span(jobs, now), jobs: jobs.map((j) => ({ ...lineOf(j, now), url: j.url, steps: j.steps.map((s) => lineOf(s, now)) })), steps: [],
  });

  if (jobs.length === 0) return { ...env("waiting"), note: "No checks from GitHub." };
  if (any("failed")) return env("failed");
  if (any("stopped")) return env("failed", "Stopped");
  if (any("running")) return env("running");
  if (any("waiting")) return env("waiting");
  return env(jobs.every((j) => j.status === "skipped") ? "skipped" : "passed");
}

/** span goes from the first start to the last finish, because jobs run side by side. */
function span(jobs: Job[], now?: number): number | undefined {
  const ran = jobs.filter((j) => j.status !== "waiting" && j.status !== "skipped" && !isUnset(j.started));
  if (ran.length === 0) return undefined;
  const ends = ran.map((j) => (j.status === "running" ? now : isUnset(j.finished) ? undefined : hubTime(j.finished).getTime()));
  if (ends.includes(undefined)) return undefined;
  return Math.max(0, Math.round((Math.max(...(ends as number[])) - Math.min(...ran.map((j) => hubTime(j.started).getTime()))) / 1000));
}

const skipsUAT = (lane?: string) => lane === "quick" || lane === "no-ship";

function whySkipped(lane: string | undefined, dev: Env): string {
  if (lane === "quick") return "Quick changes touch one feature, so they skip UAT.";
  if (lane === "no-ship") return "Nothing that runs changed.";
  return dev.state === "failed" ? "DEV didn't pass, so UAT didn't run." : "UAT didn't run.";
}

const capital = (text: string) => text.charAt(0).toUpperCase() + text.slice(1);

/** laneGate is between DEV and UAT: how much testing this change needs. */
export function laneGate(lane: string | undefined, dev: Env, uat: Env): Gate {
  const state = dev.state === "failed" ? "shut" : uat.state === "skipped" ? "skip" : dev.state === "passed" ? "open" : "wait";
  if (!lane) return { state, title: "No lane yet", text: "" };
  return { state, title: capital(lane), text: skipsUAT(lane) ? "skips UAT" : "needs UAT" };
}

/** mergeGate is between UAT and PROD: nothing ships before someone merges it. */
export function mergeGate(c: Change, dev: Env, uat: Env): Gate {
  if (c.merged) return { state: "open", title: "Merged", text: isUnset(c.merged_at) ? "" : stamp(hubTime(c.merged_at)) };
  if (!c.open) return { state: "shut", title: "Closed", text: "not merged" };
  const gate = (state: Gate["state"], text: string): Gate => ({ state, title: "Merge", text });
  const done = (e: Env) => e.state === "passed" || e.state === "skipped";
  if (dev.state === "failed") return gate("shut", "DEV is red");
  if (uat.state === "failed") return gate("shut", "UAT is red");
  if (!done(dev)) return gate("wait", "waiting for DEV");
  if (!done(uat)) return gate("wait", "waiting for UAT");
  return gate("you", "ready for you");
}

/** isCommit compares a full commit with the short start of one. */
const isCommit = (full: string | undefined, start: string) => start.length >= 7 && !!full?.startsWith(start);

/** runOf is the newest run that shipped this change, or tried to. The hub sends the newest first. */
export const runOf = (c: Change, runs: Run[]) => runs.find((r) => isCommit(c.merged, r.commit));

/** shippedWith is the first change merged after c that went live. Main has both, so c went with it. */
function shippedWith(c: Change, all: Change[], runs: Run[]): { change: Change; run: Run } | undefined {
  if (isUnset(c.merged_at)) return undefined;
  const merged = hubTime(c.merged_at).getTime();
  return all
    .filter((o) => o.merged && !isUnset(o.merged_at) && hubTime(o.merged_at).getTime() > merged)
    .flatMap((change) => runs.filter((r) => isCommit(change.merged, r.commit) && liveAt(r)).map((run) => ({ change, run })))
    .sort((a, b) => liveAt(a.run)!.getTime() - liveAt(b.run)!.getTime())[0];
}

const canaryShares = [5, 25, 50, 100]; // percent of visitors, like theseus ship

export interface Share {
  percent: number;
  at: "done" | "now" | "next";
}

const sharesAt = (share: number): Share[] => canaryShares.map((percent) => ({ percent, at: percent < share ? "done" : percent === share ? "now" : "next" }));

/** shareOf is how many visitors have a run's canary. A share from a canary that's down, or a router that's quiet, says nothing about now. */
const shareOf = (commit: string, v?: View) => (v?.canary?.health === "up" && isCommit(commit, v.canary.commit) ? v.canary.share : undefined);

/** prodOf is the last environment. runs is missing when the hub couldn't say, and v when no router has reported. */
export function prodOf(c: Change, all: Change[], runs: Run[] | undefined, v: View | undefined, now?: number): Env {
  const env = (state: EnvState, word: string, more: Partial<Env> = {}): Env => ({ state, word, jobs: [], steps: [], ...more });

  if (!c.merged) return env("waiting", "Not yet", { note: c.open ? "Nothing ships until this is merged." : "Closed without merging." });
  const run = runs && runOf(c, runs);
  if (!run && c.lane === "no-ship") return env("skipped", "Skipped", { note: "Nothing to ship." });
  if (!runs) return env("unknown", "Not known", { note: "Can't load runs." });

  const live = v?.copies.find((copy) => copy.id === "new");
  if (!run || (run.status !== "running" && run.status !== "shipped")) {
    const later = shippedWith(c, all, runs);
    if (later) return env("passed", "Shipped", { note: `Shipped with #${later.change.number}.`, run: later.run.id });
  }
  if (!run) return env("ready", "Ready to ship", { note: "Run theseus ship." });

  const steps = run.steps.map((s): Line => ({ name: s.name, status: stepStatus(s, run), seconds: lasted(s.started, s.finished, run.status === "running" ? now : undefined) }));
  const more: Partial<Env> = { run: run.id, steps, seconds: lasted(run.started, run.finished, run.status === "running" ? now : undefined) };

  if (run.status === "running") {
    const step = run.steps.find((s) => s.status === "running") ?? run.steps.at(-1);
    if (step?.name !== "Canary") return env("running", step?.name ?? "Starting", more);
    const share = shareOf(c.merged, v);
    const shares = share === undefined ? undefined : sharesAt(share);
    return env("canary", "Canary", { ...more, shares });
  }
  if (run.status !== "shipped") return env("failed", runWord(run), more);
  if (live?.health === "down" && isCommit(c.merged, live.commit)) return env("passed", "Shipped", { ...more, note: "New is down, so nobody is on it." });
  if (!live?.commit || live.health === "unknown") return env("passed", "Shipped", { ...more, note: "The router isn't reporting, so it may not be live." });
  return env("passed", isCommit(c.merged, live.commit) ? "Live" : "Shipped", more);
}

/** whyOf splits a line like "careful   listed as careful  worker/schema.sql". */
export function whyOf(line: string): Why {
  const [lane = "", reason = "", ...file] = line.trim().split(/\s{2,}/);
  return { lane, reason, file: file.join("  ") };
}

const sentence = (text: string) => (/[.!?]$/.test(text) ? text : `${text}.`);

/** wentBack says which features left for Old after a run shipped, and why. */
export const wentBack = (switched: SwitchEvent[]) =>
  switched.map((e) => `${e.feature} went back to the last version at ${stamp(hubTime(e.at))}. ${sentence(pinReason(e.reason).text)}`);

/** changeView is everything the page says about one change. */
export function changeView(c: Change, data: PipelineData, v: View | undefined, times: { github?: number; hub?: number }): ChangeView {
  const dev = checksOf(c.jobs, "dev", times.github);
  let uat = checksOf(c.jobs, "uat", times.github);
  if (uat.state === "skipped") uat = { ...uat, jobs: [], note: whySkipped(c.lane, dev) };
  const prod = prodOf(c, data.github.changes, data.runs, v, times.hub);
  const switched = data.runs?.find((r) => r.id === prod.run)?.switched ?? [];
  return {
    change: c, dev, uat, prod,
    laneGate: laneGate(c.lane, dev, uat),
    mergeGate: mergeGate(c, dev, uat),
    noWayBack: c.jobs.some((j) => j.steps.some((s) => s.name === "Can we still go back to the last one?" && s.status === "failed")),
    wentBack: wentBack(switched),
    why: c.why.filter((line) => line.trim()).map(whyOf),
  };
}

/** newestFirst puts the change that moved last on top. */
export const newestFirst = (changes: Change[]) =>
  changes.toSorted((a, b) => (isUnset(b.updated) ? 0 : hubTime(b.updated).getTime()) - (isUnset(a.updated) ? 0 : hubTime(a.updated).getTime()) || b.number - a.number);

/** pipelineWait is the ms until the next question: sooner while something is running. */
export function pipelineWait(last?: PipelineData): number {
  const jobs = last?.github.changes.some((c) => c.jobs.some((j) => j.status === "running"));
  const ship = last?.runs?.some((r) => r.status === "running");
  return jobs || ship || last?.overview?.router.canary ? 3000 : 10000;
}

const quietAfter = 120; // seconds. theseus start asks GitHub every 10 to 30

export interface Source {
  old: boolean; // don't count on it, so running clocks stop
  alert?: Alert;
}

/**
 * sourceOf says if GitHub's answer can be trusted. goodAt is when this page last saw an answer without
 * a problem. The hub only says when it last asked, so without goodAt the list's age isn't known.
 */
export function sourceOf(g: Changes, waited: number, now: number, goodAt?: number): Source {
  const asked = g.seconds_ago + waited;
  if (g.problem) {
    const age = goodAt === undefined ? "This list is older than the last try" : `This list is from ${stamp(new Date(goodAt), new Date(now))}. Last try`;
    return { old: true, alert: { bad: true, title: sentence(g.problem), text: g.changes.length || goodAt !== undefined ? `${age},` : "Last try", ago: asked } };
  }
  if (asked > quietAfter) return { old: true, alert: { bad: false, title: "Theseus stopped asking GitHub.", text: "Run theseus start in this app's folder. This list is from", ago: asked } };
  return { old: false };
}

// ---- Coming next, and the latest release ----

export interface Next {
  view: ChangeView;
  word: string;
  ready: boolean; // only a person can ship it
}

const mostNext = 4;

/** comingNext lists changes that aren't live yet, the ones to ship first. Closed ones, and ones with nothing to ship, never will be. */
export function comingNext(all: ChangeView[]): Next[] {
  return all
    .filter(({ change, prod }) => (change.open || change.merged) && !["passed", "skipped", "unknown"].includes(prod.state) && !(change.open && change.lane === "no-ship"))
    .map((view) => ({ view, word: nextWord(view), ready: view.prod.state === "ready" }))
    .sort((a, b) => Number(b.ready) - Number(a.ready))
    .slice(0, mostNext);
}

function nextWord({ change, dev, uat, prod, mergeGate }: ChangeView): string {
  if (change.merged) return prod.state === "running" ? "In PROD" : prod.state === "failed" ? `${prod.word} in PROD` : prod.word;
  for (const [name, env] of [["DEV", dev], ["UAT", uat]] as const) {
    if (env.state === "failed") return `${name} ${env.word.toLowerCase()}`;
    if (env.state === "running") return `In ${name}`;
  }
  return mergeGate.state === "you" ? "Ready to merge" : capital(mergeGate.text);
}

/** endedAt is how a run ended and where, like "Failed at Canary". */
export function endedAt(run: Run): string {
  if (run.status === "shipped") return runWord(run);
  const step = run.steps.find((s) => s.status === "failed") ?? run.steps.find((s) => s.status === "running") ?? (run.status === "running" ? run.steps.at(-1) : undefined);
  return step ? `${runWord(run)} at ${step.name}` : runWord(run);
}

export const wentWrong = (run: Pick<Run, "status">) => run.status === "failed" || run.status === "blocked" || run.status === "stopped";

/** releaseShares is how far a run's canary got. Without a Canary step, or when nobody knows the share, there's nothing to show. */
export function releaseShares(run: Run, v?: View): Share[] | undefined {
  const canary = run.steps.find((s) => s.name === "Canary");
  if (!canary) return undefined;
  if (canary.status === "passed") return liveAt(run) ? sharesAt(101) : sharesAt(wentWrong(run) ? 99 : 100);
  const share = run.status === "running" ? shareOf(run.commit, v) : undefined;
  return share === undefined ? undefined : sharesAt(share);
}

/** releaseNote is the line under the latest release. */
export function releaseNote(run: Run, v: View | undefined, now: number): string {
  const share = run.status === "running" && run.steps.at(-1)?.name === "Canary" ? shareOf(run.commit, v) : undefined;
  if (share !== undefined) return `${v!.canary!.visits.toLocaleString()} ${v!.canary!.visits === 1 ? "visit" : "visits"} at ${share}%, ${v!.canary!.errors.toLocaleString()} failed`;
  const seconds = took(run, run, now);
  if (run.status === "running") return [endedAt(run), seconds !== undefined && `${duration(seconds)} so far`].filter(Boolean).join(", ");
  const ago = isUnset(run.finished) ? "" : `${short((now - hubTime(run.finished).getTime()) / 1000)} ago`;
  return [wentWrong(run) ? endedAt(run) : seconds !== undefined && `Took ${duration(seconds)}`, ago].filter(Boolean).join(", ");
}

// ---- Visits each minute ----

const minute = 60000; // ms
const minutes = 60; // in the chart
const late = 10000; // ms. The router may still be sending a minute that just ended

/** Mark is something that happened, for a line in the chart. */
export interface Mark {
  at: number;
  kind: "release" | "old" | "new";
  label: string;
  text: string;
}

export interface Column {
  at: number;
  off: boolean; // the router was off, so nobody counted
  old: number;
  new: number;
  canary: number;
  nobody: number; // they came, but no copy was up
  failed: number;
  features: Minute["features"];
  marks: Mark[];
}

/** hourOf puts the last 60 full minutes in a row, and says which ones are missing. asked is when the hub answered. */
export function hourOf(list: Minute[], asked: number, marks: Mark[] = []): Column[] {
  const byTime = new Map(list.map((m) => [Math.floor(hubTime(m.at).getTime() / minute) * minute, m]));
  let last = Math.floor(asked / minute) * minute - minute;
  if (!byTime.has(last) && asked - (last + minute) < late) last -= minute;
  last = Math.max(last, ...byTime.keys()); // the hub's clock may be a little ahead
  return Array.from({ length: minutes }, (_, i): Column => {
    const at = last - (minutes - 1 - i) * minute;
    const m = byTime.get(at);
    return {
      at, off: !m, old: m?.old.visits ?? 0, new: m?.new.visits ?? 0, canary: m?.canary.visits ?? 0, nobody: m?.nobody.visits ?? 0,
      failed: m ? m.old.errors + m.new.errors + m.canary.errors + m.nobody.visits : 0,
      features: m?.features ?? {}, marks: marks.filter((e) => e.at >= at && e.at < at + minute),
    };
  });
}

/** marksOf finds what happened: releases, a canary that's going, and features that moved. Oldest first. */
export function marksOf(runs: Run[], history: SwitchEvent[]): Mark[] {
  const list = history.map((e): Mark => {
    const old = e.action === "pinned";
    return { at: hubTime(e.at).getTime(), kind: old ? "old" : "new", label: `${cutName(e.feature)} to ${old ? "Old" : "New"}`, text: `${e.feature} ${old ? "moved to Old" : "back on New"}` };
  });
  for (const r of runs) {
    const live = liveAt(r);
    const canary = r.status === "running" && r.steps.find((s) => s.name === "Canary" && !isUnset(s.started));
    if (live) list.push({ at: live.getTime(), kind: "release", label: `Shipped ${shortCommit(r.commit)}`, text: `Shipped ${shortCommit(r.commit)}` });
    else if (canary) list.push({ at: hubTime(canary.started).getTime(), kind: "release", label: "Canary", text: `Canary of ${shortCommit(r.commit)} started` });
  }
  return list.sort((a, b) => a.at - b.at);
}

const cutName = (name: string) => (name.length > 18 ? `${name.slice(0, 17)}…` : name);

export interface PlacedMark extends Mark {
  column: number; // 60 is the minute that's still going
  x: number; // the middle of its column, from 0 to 1
  side?: "right" | "left"; // where its label fits. Without one it only has a line
}

/** placeMarks gives a label to the newest mark first, and to older ones only where it touches no other. width is the chart's, in px. */
export function placeMarks(marks: Mark[], hour: Column[], width: number): PlacedMark[] {
  const start = hour[0]!.at;
  const taken: [number, number][] = [];
  return marks
    .filter((m) => m.at >= start)
    .toReversed()
    .map((m): PlacedMark => {
      const column = Math.min(hour.length, Math.floor((m.at - start) / minute));
      const part = Math.min(1, (column + 0.5) / hour.length);
      const x = part * width;
      const size = m.label.length * 7 + 12; // a little more than it needs
      const spots = { right: [x, x + size], left: [x - size, x] } as const;
      const side = (["right", "left"] as const).find((s) => {
        const [from, to] = spots[s];
        return from >= 0 && to <= width && taken.every(([a, b]) => to <= a || from >= b);
      });
      if (side) taken.push([...spots[side]]);
      return { ...m, column, x: part, side };
    })
    .reverse();
}

/** roundUp finds a round number that's big enough for an axis. Half of it is round too. */
export function roundUp(most: number, least = 2): number {
  for (let ten = 1; ; ten *= 10) for (const n of [2, 4, 5, 6, 8, 10]) if (n * ten >= Math.max(most, least) && (n * ten) % 2 === 0) return n * ten;
}

export const answered = (c: Column) => c.old + c.new + c.canary + c.nobody;

export interface Tick {
  off: boolean;
  fine: number; // percent of the busiest minute
  failed: number;
}

/** sparkOf is a feature's last hour, on its own scale. */
export function sparkOf(name: string, hour: Column[]): { ticks: Tick[]; text: string } {
  const counts = hour.map((c) => (Object.hasOwn(c.features, name) ? c.features[name]! : { visits: 0, errors: 0 }));
  const most = Math.max(1, ...counts.map((c) => c.visits));
  const sum = (key: "visits" | "errors") => counts.reduce((total, c) => total + c[key], 0);
  return {
    ticks: counts.map((c, i) => ({ off: hour[i]!.off, fine: ((c.visits - c.errors) / most) * 100, failed: (c.errors / most) * 100 })),
    text: `${sum("visits").toLocaleString()} visits in the last hour, ${sum("errors").toLocaleString()} failed`,
  };
}

/** minuteText is one minute in words, for the tooltip's reader and the table. */
export function minuteText(c: Column): [name: string, count: number][] {
  return [["Old", c.old], ["New", c.new], ...(c.canary ? [["Canary", c.canary] as [string, number]] : []), ...(c.nobody ? [["No copy up", c.nobody] as [string, number]] : []), ["Failed", c.failed]];
}
