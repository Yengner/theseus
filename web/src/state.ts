// Turns the hub's JSON into what the page shows. No React in here, so it's easy to test.

import type { Canary, Feature, Overview, Run, Step, SwitchEvent } from "./api.ts";
import { hubTime, isUnset } from "./time.ts";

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
export const marks: Record<string, string> = { passed: "✓", shipped: "✓", failed: "✕", blocked: "✕", stopped: "–", running: "●" };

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
