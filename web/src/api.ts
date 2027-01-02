// The hub's JSON, as sent by internal/hub and internal/api. Reading needs no key.

export interface Version {
  commit: string;
  port: number;
}

export interface Feature {
  name: string;
  shared: boolean;
  visits: number; // last minute, on the copy the feature uses right now
  errors: number;
  trouble?: string; // why a person is needed
  switching?: boolean; // Theseus is moving it to old
}

/** Canary is a new copy that only some visitors get, and what the router saw since share last changed. */
export interface Canary extends Version {
  share: number; // how many of 100 visitors get it
  up: boolean;
  features: Feature[]; // only those it was asked for
}

export interface SwitchEvent {
  feature: string;
  action: string; // "pinned" (went to old) or "unpinned" (back on new)
  reason: string;
  at: string; // "2026-12-30 00:26:53", in UTC
}

export interface Overview {
  router: {
    canary?: Canary; // only while a release is in canary
    running: { new: Version; old: Version };
    new_up: boolean;
    old_up: boolean;
    features: Feature[];
  };
  seconds_ago: number;
  pins: SwitchEvent[];
  history: SwitchEvent[];
}

export interface Step {
  name: string;
  status: string;
  started: string;
  finished: string; // starts with "0001" while it's running
  output?: string;
}

export interface Run {
  id: string;
  commit: string;
  title: string;
  status: string;
  started: string;
  finished: string;
  steps: Step[];
  switched: SwitchEvent[];
  unchecked?: string; // why a person shipped it without asking GitHub
}

export interface JobStep {
  name: string;
  status: string; // waiting, running, passed, failed, skipped or stopped
  started: string;
  finished: string;
}

/** Job is one check that GitHub ran. */
export interface Job extends JobStep {
  stage: string; // "dev" or "uat"
  url: string;
  steps: JobStep[];
}

/** Change is one pull request, and how far it got on GitHub. */
export interface Change {
  number: number;
  title: string;
  branch: string;
  author: string;
  url: string;
  commit: string;
  merged?: string; // the commit it became on main
  merged_at: string;
  open: boolean;
  updated: string;
  lane?: string; // missing until GitHub picks one, and on older pull requests
  why: string[];
  jobs: Job[];
}

export interface Changes {
  changes: Change[];
  problem?: string; // why the list may be out of date
  seconds_ago: number; // since Theseus last asked GitHub, even if GitHub didn't answer
}

export interface Count {
  visits: number;
  errors: number;
}

/** Minute is everyone who visited during one minute. A minute that isn't in the list means the router was off. */
export interface Minute {
  at: string; // when it started
  new: Count;
  old: Count;
  canary: Count;
  nobody: Count; // no copy was up, so all of these failed
  features: Record<string, Count>; // only those with visits
}

/** PipelineData is everything the Pipeline page needs, asked at one moment so the parts agree. */
export interface PipelineData {
  github: Changes;
  runs?: Run[]; // missing when the hub couldn't say
  overview?: Overview; // the same, or no router has reported
}

/** NotFound means the hub answered, and has nothing for this app. */
export class NotFound extends Error {}

async function get(path: string, signal: AbortSignal): Promise<unknown> {
  const res = await fetch(path, { signal, headers: { Accept: "application/json" } });
  if (res.status === 404) throw new NotFound((await res.text()).trim());
  if (!res.ok) throw new Error(`The hub replied with status ${res.status}`);
  return res.json();
}

const service = (app: string) => `/v1/services/${encodeURIComponent(app)}`;

// Go writes an empty list as null, so every list gets a default here.

export async function getOverview(app: string, signal: AbortSignal): Promise<Overview> {
  const o = (await get(`${service(app)}/overview`, signal)) as Overview;
  const none: Version = { commit: "", port: 0 };
  const { canary } = o.router;
  return {
    ...o,
    router: {
      ...o.router,
      canary: canary && { ...canary, features: canary.features ?? [] },
      running: { new: o.router.running?.new ?? none, old: o.router.running?.old ?? none },
      features: o.router.features ?? [],
    },
    pins: o.pins ?? [],
    history: o.history ?? [],
  };
}

export async function getRuns(app: string, signal: AbortSignal): Promise<Run[]> {
  const runs = ((await get(`${service(app)}/runs`, signal)) as Run[] | null) ?? [];
  return runs.map((r) => ({ ...r, steps: r.steps ?? [], switched: r.switched ?? [] }));
}

/** getRun returns one run with all its output. It never says what was switched later; only the list does. */
export async function getRun(app: string, id: string, signal: AbortSignal): Promise<Run> {
  const run = (await get(`${service(app)}/runs/${encodeURIComponent(id)}`, signal)) as Run;
  return { ...run, steps: run.steps ?? [], switched: run.switched ?? [] };
}

export async function getChanges(app: string, signal: AbortSignal): Promise<Changes> {
  const c = (await get(`${service(app)}/changes`, signal)) as Changes;
  return {
    ...c,
    changes: (c.changes ?? []).map((x) => ({ ...x, why: x.why ?? [], jobs: (x.jobs ?? []).map((j) => ({ ...j, steps: j.steps ?? [] })) })),
  };
}

/** getTraffic returns the last hour, oldest first, without the minute that's still going. */
export async function getTraffic(app: string, signal: AbortSignal): Promise<Minute[]> {
  const list = ((await get(`${service(app)}/traffic`, signal)) as Minute[] | null) ?? [];
  return list.map((m) => ({ ...m, features: m.features ?? {} }));
}

export async function getPipeline(app: string, signal: AbortSignal): Promise<PipelineData> {
  const [github, runs, overview] = await Promise.all([
    getChanges(app, signal),
    getRuns(app, signal).catch(() => undefined),
    getOverview(app, signal).catch(() => undefined),
  ]);
  return { github, runs, overview };
}
