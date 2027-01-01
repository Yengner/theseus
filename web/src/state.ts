// Turns the hub's JSON into what the page shows. No React in here, so it's easy to test.

import type { Canary, Change, Changes, Feature, Job, JobStep, Overview, PipelineData, Run, Step, SwitchEvent } from "./api.ts";
import { hubTime, isUnset, stamp } from "./time.ts";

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

/** Copy is New or Old under Running copies. The canary has its own type, because its visits mean something else. */
export interface Copy {
  id: CopyId;
  name: string;
  commit: string; // "" when the hub wasn't told
  port: number;
  health: Health;
  visits: number; // last minute
  part: number; // how much of everything it gets, from 0 to 1. The wire uses this
  percent?: number; // the same, rounded so that all rows add up to 100. Missing without visits
  title?: string; // these two come from the run that shipped it, if the hub still has it
  liveAt?: Date;
}

export interface CanaryCopy {
  commit: string;
  port: number;
  health: Health;
  share: number; // percent of visitors who get it
  visits: number; // since the share last changed, so never add these to a copy's visits
  errors: number;
}

export interface View {
  hubLost: boolean;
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

  const canary = router.canary && canaryCopy(router.canary, stale);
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
      part: visits ? ((visitsOf(id) / visits) * rest) / 100 : 0,
      percent: visits ? (id === "new" ? newPercent : rest - newPercent) : undefined,
      title: ship?.title,
      liveAt: ship && liveAt(ship),
    };
  });

  // The router's name for everything outside theseus.yaml. Someone may have a real feature called that.
  const listed = features.some((f) => f.name === "other");
  const other = listed ? undefined : router.canary?.features.find((f) => f.name === "other" && f.visits > 0);

  return { hubLost, stale, routerAge, canary, other: other && failedOf(other), copies, features, visits };
}

function canaryCopy(c: Canary, stale: boolean): CanaryCopy {
  return {
    commit: c.commit,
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
  if (o.pins.some((p) => p.feature === name)) return { text: "stays on old", bad: false };
  const f = canary.features.find((f) => f.name === name);
  return f?.visits ? failedOf(f) : { text: "–", bad: false };
}

/** failedOf is bad at the same limits theseus ship uses to stop a release. */
function failedOf(f: Feature): Cell {
  return { text: `${f.errors.toLocaleString()} of ${f.visits.toLocaleString()}`, bad: f.errors >= 3 && errorRate(f) >= 0.1 };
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

export const pinnedBecause = (pin: SwitchEvent) => {
  const { auto, text } = pinReason(pin.reason);
  return auto ? `${text} on new` : text;
};

const failed = (f: Feature) => `${f.errors.toLocaleString()} of ${f.visits.toLocaleString()} visits failed`;

/** reason is why a feature isn't simply on new and working. */
export function reason(f: FeatureView, v: View): string {
  const parts: string[] = [];
  if (f.broken) parts.push(f.copy === "new" ? "New is down" : "Old is down");
  if (f.trouble) parts.push(f.trouble);
  if (f.moving) parts.push("Trying old");
  if (f.pin) parts.push(pinnedBecause(f.pin));
  else if (f.copy === "old" && !v.stale) parts.push("New is down");
  return parts.join(". ");
}

export interface Alert {
  bad: boolean; // false: worth knowing, but visitors are fine
  title: string;
  text: string;
  ago?: number; // seconds. Kept apart, so a screen reader doesn't read every tick
}

const maxOfOneKind = 3; // more than this share one alert

/** alerts lists what's wrong, worst first. */
export function alerts(v: View): Alert[] {
  if (v.hubLost) return [{ bad: true, title: "Hub is not answering.", text: "Last router report", ago: v.routerAge }];
  if (v.stale) return [{ bad: true, title: "Router is not reporting.", text: "Last report", ago: v.routerAge }];

  const list: Alert[] = [];
  const names = (fs: FeatureView[]) => fs.map((f) => f.name).join(", ");
  const newUp = v.copies.some((c) => c.id === "new" && c.health === "up");
  const oldUp = v.copies.some((c) => c.id === "old" && c.health === "up");
  const pinned = v.features.filter((f) => f.pin);

  if (!newUp && !oldUp) {
    const shipped = v.copies.some((c) => c.commit);
    return [{ bad: true, title: "New and old are down.", text: shipped ? "No feature can load." : "Nothing has been shipped." }];
  }
  if (!newUp) list.push({ bad: true, title: "New is down.", text: "Every feature is on old." });
  if (!oldUp) list.push({ bad: true, title: "Old is down.", text: pinned.length ? `Can't load: ${names(pinned)}` : "Nothing to fall back to." });

  const trouble = v.features.filter((f) => f.trouble);
  if (trouble.length > maxOfOneKind) list.push({ bad: true, title: `${trouble.length} features need a person.`, text: names(trouble) });
  else for (const f of trouble) list.push({ bad: true, title: `${f.name} needs a person.`, text: `${f.trouble}.` });

  const moving = v.features.filter((f) => f.moving && !f.trouble);
  if (moving.length > maxOfOneKind) list.push({ bad: true, title: `${moving.length} features are failing on new.`, text: `Trying old: ${names(moving)}` });
  else for (const f of moving) list.push({ bad: true, title: `${f.name} is failing on new.`, text: `${f.errors ? `${failed(f)}. ` : ""}Trying old.` });

  // With a copy down, the alerts above already cover these.
  const onOld = newUp && oldUp ? pinned.filter((f) => !f.trouble) : [];
  if (onOld.length === 1) list.push({ bad: false, title: `${onOld[0]!.name} is on old.`, text: `${pinnedBecause(onOld[0]!.pin!)}. Old is healthy.` });
  else if (onOld.length) list.push({ bad: false, title: `${onOld.length} features are on old.`, text: names(onOld) });
  return list;
}

export const errorRate = (f: Feature) => (f.visits ? f.errors / f.visits : 0);

/** inOrder puts features that need a look first, then the busiest. */
export function inOrder(features: FeatureView[]): FeatureView[] {
  const rank = (f: FeatureView) => (f.trouble || f.broken || f.moving ? 0 : f.copy === "old" ? 1 : 2);
  return features.toSorted(
    (a, b) => rank(a) - rank(b) || errorRate(b) - errorRate(a) || b.visits - a.visits || a.name.localeCompare(b.name),
  );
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
  title: string;
  text: string;
}

export const shortCommit = (commit: string) => commit.slice(0, 7);

/** activity mixes feature switches with ships that went live, newest first. */
export function activity(events: SwitchEvent[], runs: Run[]): Happening[] {
  const switches = events.map((e, i): Happening => ({
    key: `${e.at} ${e.feature} ${e.action} ${events.length - i}`,
    at: hubTime(e.at),
    title: e.action === "pinned" ? `${e.feature} moved to old` : `${e.feature} back on new`,
    text: e.action === "pinned" ? pinReason(e.reason).text : e.reason,
  }));
  const ships = runs.flatMap((r): Happening[] => {
    const at = liveAt(r);
    return at ? [{ key: r.id, at, title: `Shipped ${shortCommit(r.commit)}`, text: r.title }] : [];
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
  shares?: { percent: number; at: "done" | "now" | "next" }[]; // only while we know how many visitors have it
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
    const canary = v?.canary;
    // A share from a canary that's down, or from a router that went quiet, says nothing about now.
    const known = canary?.health === "up" && isCommit(c.merged, canary.commit);
    const shares = known ? canaryShares.map((percent) => ({ percent, at: percent < canary.share ? ("done" as const) : percent === canary.share ? ("now" as const) : ("next" as const) })) : undefined;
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
    wentBack: switched.map((e) => `${e.feature} went back to the last version at ${stamp(hubTime(e.at))}. ${sentence(pinReason(e.reason).text)}`),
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
