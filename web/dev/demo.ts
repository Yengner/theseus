// Test data for apps called demo-*. Only the development server loads this file,
// so none of it can reach the build. Every other app goes to the real hub.

import type { Plugin } from "vite";
import type { Canary, Change, Changes, Feature, Job, JobStep, Minute, Overview, Run, SwitchEvent } from "../src/api.ts";

const utc = (ago: number) => new Date(Date.now() - ago * 1000).toISOString().slice(0, 19).replace("T", " ");

const feature = (name: string, visits: number, errors = 0, more: Partial<Feature> = {}): Feature => ({
  name, shared: false, visits, errors, ...more,
});
const pin = (name: string, reason = "auto: 24 of 24 visits failed", ago = 250): SwitchEvent => ({
  feature: name, action: "pinned", reason, at: utc(ago),
});

const three = () => [feature("games", 148), feature("home", 212), feature("scoring", 131)];
const withLogin = (more: Partial<Feature>) => [...three(), feature("login", 40, 0, { shared: true, ...more })];

function overview(features: Feature[], more: { newUp?: boolean; oldUp?: boolean; pins?: SwitchEvent[]; history?: SwitchEvent[]; age?: number } = {}): Overview {
  const pins = more.pins ?? [];
  return {
    router: {
      running: { new: { commit: "3282b41ef367", port: 3005 }, old: { commit: "a458f5000157", port: 3002 } },
      new_up: more.newUp ?? true,
      old_up: more.oldUp ?? true,
      features,
    },
    seconds_ago: more.age ?? 1,
    pins,
    history: more.history ?? pins,
  };
}

const with_ = (list: Feature[], name: string, change: Partial<Feature>) => list.map((f) => (f.name === name ? { ...f, ...change } : f));

const longNames = [
  "account", "admin", "billing", "calendar", "checkout", "customer-notification-preferences", "dashboard", "exports",
  "home", "integrations", "internationalization-and-localization-settings", "invoices", "leads", "login", "messages",
  "onboarding", "organizationmembershipinvitations", "payments", "profile", "reports", "schedules", "search",
  "settings", "team-performance-weekly-report", "webhooks",
];
const many = () => longNames.map((name, i) => feature(name, (i * 37) % 290, i % 9 === 0 ? 1 : 0, { shared: name === "login" }));

const longTitle =
  "Rewrite how live scores are loaded so a slow stats provider can't hold up the whole page, retry with a longer wait each time, and show the last known score with its age instead of an empty box when nothing arrives (#118)";

const loopStart = Date.now();
const yesterday = [
  { ...pin("scoring", "removed the planted bug", 80000), action: "unpinned" },
  pin("scoring", undefined, 80031),
];
const quiet = () => three().map((f) => ({ ...f, visits: 0 }));
const scoringOnOld = () => overview(three(), { pins: [pin("scoring")], history: [pin("scoring"), ...yesterday] });
const calm = () => overview(three(), { history: yesterday });

const loopLength = 30; // seconds
const loopParts = { fails: 7, old: 13, back: 24 }; // when each part of it begins

/** rollbackLoop is scoring failing on New, moving to Old, and coming back, again and again. */
function rollbackLoop(): Overview {
  const seconds = (Date.now() - loopStart) / 1000;
  const t = seconds % loopLength;
  const switches = (round: number): SwitchEvent[] => {
    const ago = (at: number) => seconds - round * loopLength - at;
    const list = [{ ...pin("scoring", "the bug is gone", ago(loopParts.back)), action: "unpinned" }, pin("scoring", undefined, ago(loopParts.old))];
    return list.filter((_, i) => ago(i ? loopParts.old : loopParts.back) >= 0);
  };
  const round = Math.floor(seconds / loopLength);
  const history = [...switches(round), ...(round > 0 ? switches(round - 1) : []), ...yesterday];
  if (t >= loopParts.old && t < loopParts.back) return overview(three(), { pins: [history[0]!], history });
  return t >= loopParts.fails && t < loopParts.old ? overview(with_(three(), "scoring", { errors: 24, switching: true }), { history }) : overview(three(), { history });
}

const inCanary = (o: Overview, more: Partial<Canary> = {}): Overview => ({
  ...o,
  router: {
    ...o.router,
    canary: { commit: "c91d07ae52b4", port: 3003, share: 25, up: true, features: [feature("games", 29), feature("home", 33), feature("scoring", 24)], ...more },
  },
});

const part = 5; // seconds for each part of the canary loop

/**
 * canaryLoop ships one release through 5%, 25% and 50%, then one that fails at 25%. Every round has
 * its own commits, so New and Old follow on from the round before.
 */
function canaryLoop(): { overview: Overview; runs: Run[] } {
  const seconds = (Date.now() - loopStart) / 1000;
  const round = Math.floor(seconds / (part * 9));
  const t = seconds - round * part * 9;
  const now = Math.floor(t / part);
  const good = (n: number) => (0xc91d07ae52b4 + n * 0x0b3456789a1).toString(16).slice(-12);
  const bad = (n: number) => (0x5e20b7f3a916 + n * 0x0b3456789a1).toString(16).slice(-12);
  const portOf = (n: number) => 3003 + (((n % 3) + 3) % 3); // the three copies take turns

  const second = now >= 5;
  const share = [0, 5, 25, 50, 0, 0, 5, 25, 0][now]!;
  const live = now >= 4 ? round : round - 1;
  const o = overview(three().map((f) => ({ ...f, visits: Math.round(f.visits * (1 - share / 100)) })), { history: [] });
  o.router.running = { new: { commit: good(live), port: portOf(live) }, old: { commit: good(live - 1), port: portOf(live - 1) } };
  if (share) {
    // Counted from zero at each share, like the router does.
    const visits = (perMinute: number) => Math.round(((t - now * part) * perMinute * share) / 50);
    o.router.canary = {
      commit: second ? bad(round) : good(round), port: portOf(live + 1), share, up: true,
      features: three().map((f) => feature(f.name, visits(f.visits / 10), second && share === 25 && f.name === "games" ? visits(f.visits / 10) : 0)).filter((f) => f.visits),
    };
  }

  const release = (n: number, fails: boolean): Run => {
    const age = seconds - (n * 9 + (fails ? 5 : 0)) * part;
    const canary = (fails ? 2 : 3) * part;
    const steps: [string, number][] = [["Ask GitHub", 1], ["Build", 2], ["Start the new copy", 1], ["Check each feature", 1], ["Canary", canary]];
    if (!fails) steps.push(["Switch visitors", 1], ["Stop the spare copy", 1]);
    const lasts = steps.reduce((sum, [, s]) => sum + s, 0);
    const title = fails ? "Load games from the new stats provider (#8)" : "Show team colors on the scoring page (#6)";
    const commit = fails ? bad(n) : good(n);
    if (age >= lasts) return run(commit, title, fails ? "failed" : "shipped", age, steps, fails ? "failed" : "passed");
    let from = 0;
    const begun = steps.filter(([, s]) => (from += s) - s <= age);
    return run(commit, title, "running", age, begun, "running");
  };
  const list = [release(round, false), release(round - 1, true), release(round - 1, false)];
  if (second) list.unshift(release(round, true));
  // The status is in the id, and a link has to outlive it.
  return { overview: o, runs: list.map((r) => ({ ...r, id: `loop-${r.commit}` })) };
}

// ---- Pipeline ----

const unset = "0001-01-01T00:00:00Z";
const iso = (ago: number) => new Date(Date.now() - ago * 1000).toISOString();
const sha = (start: string) => (start + "0123456789abcdef0123456789abcdef0123456789").slice(0, 40);

type Part = [name: string, status: string, seconds: number];

/** job started ago seconds ago and took so many seconds, or is still going. */
function job(name: string, stage: string, status: string, ago: number, seconds: number, parts: Part[] = []): Job {
  const times = (status: string, ago: number, seconds: number) =>
    status === "waiting" ? { started: unset, finished: unset } : { started: iso(ago), finished: status === "running" ? unset : iso(ago - seconds) };
  let left = ago;
  const steps = parts.map(([name, status, seconds]): JobStep => {
    const step = { name, status, ...times(status, status === "running" ? seconds : left, seconds) };
    left -= seconds;
    return step;
  });
  return { name, stage, status, ...times(status, ago, seconds), url: `https://github.com/Yengner/gametime/actions/runs/1/job/${name}`, steps };
}

const devJobs = (ago: number): Job[] => [
  job("check", "dev", "passed", ago, 161, [["Load the game", "passed", 9], ["Lint", "passed", 6], ["Build", "passed", 38], ["38 tests", "passed", 72]]),
  job("lane", "dev", "passed", ago, 31),
  job("secrets", "dev", "passed", ago, 8),
];
const uatNames = ["Make the database as it is today", "Let this change update it", "Start both versions", "Does this version work?", "Can we still go back to the last one?", "Can it take a crowd?"];
const uatTakes = [4, 2, 126, 1, 1, 32];
const uatPassed = (ago: number) => job("uat", "uat", "passed", ago, 166, uatNames.map((name, i): Part => [name, "passed", uatTakes[i]!]));
const uatSkipped = (ago: number) => job("uat", "uat", "skipped", ago, 0);
/** uatRunning is at its third step, which began so many seconds ago. */
const uatRunning = (seconds: number) =>
  job("uat", "uat", "running", seconds + 10, 0, uatNames.slice(0, 5).map((name, i): Part => [name, i < 2 ? "passed" : i === 2 ? "running" : "waiting", i === 2 ? seconds : i < 2 ? uatTakes[i]! : 0]));

const change = (number: number, title: string, branch: string, lane: string | undefined, ago: number, more: Partial<Change> = {}): Change => ({
  number, title, branch, author: "Yengner", url: `https://github.com/Yengner/gametime/pull/${number}`, commit: sha(`b${number}`),
  merged_at: unset, open: true, updated: iso(ago), lane, why: [], jobs: [...devJobs(ago + 400), uatPassed(ago + 220)], ...more,
});
const mergedAs = (start: string, ago: number): Partial<Change> => ({ merged: sha(start), merged_at: iso(ago), open: false });
const shipSteps: [string, number][] = [["Ask GitHub", 2], ["Build", 48], ["Start the new copy", 3], ["Check each feature", 1], ["Canary", 64], ["Switch visitors", 2]];

interface Pipeline {
  changes: Changes;
  overview: Overview;
  runs: Run[];
}

function mockup(): Pipeline {
  const scoring = pin("scoring", undefined, 6780);
  const overviewNow = overview(three(), { pins: [scoring] });
  overviewNow.router.running = { new: { commit: "c14c14c14c14", port: 3005 }, old: { commit: "a458f5000157", port: 3002 } };
  const live = run("c14c14c14c14", "Bigger scoreboard on the scoring page (#14)", "shipped", 7190, shipSteps);
  live.switched = [scoring];
  return {
    overview: inCanary(overviewNow, { commit: "c16c16c16c16" }),
    runs: [run("c16c16c16c16", "Save pages for 10 seconds and add /healthz (#16)", "running", 98, [...shipSteps.slice(0, 4), ["Canary", 44]], "running"), live],
    changes: {
      seconds_ago: 8,
      changes: [
        change(18, "Rename description to details", "rename-column", "careful", 20, {
          jobs: [...devJobs(340), job("uat", "uat", "failed", 160, 134, uatNames.map((name, i): Part => [name, i < 4 ? "passed" : i === 4 ? "failed" : "skipped", i < 5 ? uatTakes[i]! : 0]))],
          why: ["careful   listed as careful  worker/schema.sql", "standard  used by games, home, scoring  src/lib/db.ts", "standard  in no feature, so it could affect all of them  worker/store.go", "no-ship   doesn't run  tests/pages.test.ts"],
        }),
        change(17, "Add a page for each team", "team-page", "standard", 250, {
          jobs: [...devJobs(240), uatRunning(52)],
          why: ["standard  adds /teams/[id]  src/app/teams/[id]/page.tsx", "standard  only adds a feature  theseus.yaml"],
        }),
        change(16, "Save pages for 10 seconds and add /healthz", "saved-pages", "careful", 1290, {
          ...mergedAs("c16c16c16c16", 1290),
          why: ["careful   Lane: careful, because it changes what three tests check", "standard  adds /healthz  src/app/healthz/route.ts", "standard  changes several features: games, home, scoring"],
        }),
        change(14, "Bigger scoreboard on the scoring page", "scoreboard", "quick", 7200, {
          ...mergedAs("c14c14c14c14", 7200), jobs: [...devJobs(7600), uatSkipped(7430)], why: ["quick     only scoring  src/app/games/[id]/scoring/page.tsx"],
        }),
        change(12, "Explain how to run GameTime", "readme", "no-ship", 10900, {
          ...mergedAs("c12c12c12c12", 10900), jobs: [...devJobs(11300), uatSkipped(11130)], why: ["no-ship   doesn't run  README.md"],
        }),
      ],
    },
  };
}

/** ready has the three that are nearly there: one to merge, one to ship, and one that went with a newer one. */
function readyOnes(): Pipeline {
  const o = calm();
  o.router.running.new.commit = "c19c19c19c19";
  return {
    overview: o,
    runs: [run("c19c19c19c19", "Show who is serving (#19)", "shipped", 3000, shipSteps)],
    changes: {
      seconds_ago: 3,
      changes: [
        change(21, "Show the last five plays", "last-plays", "standard", 300, { ...mergedAs("c21c21c21c21", 300), why: ["standard  used by games, scoring  src/lib/plays.ts"] }),
        change(22, "Keep the score when the network drops", "offline-score", "careful", 700, { why: ["careful   listed as careful  src/lib/db.ts"] }),
        change(19, "Show who is serving", "serving", "quick", 3100, { ...mergedAs("c19c19c19c19", 3100), jobs: [...devJobs(3500), uatSkipped(3330)], why: ["quick     only scoring  src/app/games/[id]/scoring/serve.tsx"] }),
        change(18, "Round the team logos", "logos", "quick", 3600, { ...mergedAs("c18c18c18c18", 3600), jobs: [...devJobs(4000), uatSkipped(3830)], why: ["quick     only games  src/app/games/logo.tsx"] }),
      ],
    },
  };
}

/** longOnes has 15 changes with every ending, long names, and pull requests from before lanes. */
function longOnes(): Pipeline {
  const path = "src/app/organizations/[organization]/settings/notification-preferences/customer-notification-preferences-and-delivery-schedule.server.tsx";
  const o = calm();
  o.router.running.new.commit = "e03e03e03e03";
  const long = (i: number): Change => {
    const number = 140 - i;
    const ago = 30 + i * 9000;
    const word = "organizationmembershipinvitations".repeat(3);
    if (i === 0) {
      return change(number, longTitle, `yengner/${word}`, "careful", ago, {
        jobs: [job("check-everything-on-the-oldest-and-newest-supported-versions", "dev", "failed", 300, 200, [["Load the game", "passed", 9], [`Test ${path}`, "failed", 72], ["Build", "skipped", 0]]), job("lane", "dev", "passed", 300, 31), uatSkipped(90)],
        why: [`careful   Lane: careful, because ${longTitle}`, ...Array.from({ length: 12 }, (_, n) => `standard  used by ${longNames.slice(n, n + 9).join(", ")}  ${path}`)],
      });
    }
    if (i === 1) return change(number, "Bump the npm_and_yarn group across 2 directories with 14 updates", "dependabot/npm_and_yarn/npm_and_yarn-4f1c0d0a7e", undefined, ago, { author: "dependabot[bot]", jobs: devJobs(ago + 400).slice(0, 1) });
    if (i === 2) return change(number, word, "one-word", undefined, ago, { jobs: [] });
    if (i === 3) return change(number, `${longTitle} (again)`, "again", "standard", ago, { ...mergedAs("e03e03e03e03", ago), why: [`standard  in no feature, so it could affect all of them  ${path}`] });
    if (i === 4) return change(number, "Try another stats provider", "other-stats", "standard", ago, { open: false });
    if (i === 5) return change(number, "Stop the checks halfway", "halfway", "standard", ago, { jobs: [...devJobs(ago + 400), job("uat", "uat", "stopped", ago + 200, 30, [["Start both versions", "stopped", 30]])] });
    return change(number, i % 3 ? `Change number ${number}` : longTitle, `change-${number}`, i % 2 ? "quick" : undefined, ago, mergedAs(`e0${i.toString(16)}e0${i.toString(16)}e0${i.toString(16)}e0${i.toString(16)}`, ago));
  };
  return { overview: o, runs: [run("e03e03e03e03", longTitle, "shipped", 26000, allSteps)], changes: { seconds_ago: 21, changes: Array.from({ length: 15 }, (_, i) => long(i)) } };
}

/**
 * pipelineLoop takes one change from DEV to live, about 3 seconds for each part, and starts again.
 * Another change is always in UAT. Without it, nothing runs while the first one waits for a person,
 * and then the page only asks every 10 seconds.
 */
function pipelineLoop(): Pipeline {
  const each = 3;
  const names = ["dev", "uat", "merge", "ship", "Build", "Check each feature", "5", "25", "50", "Switch visitors", "live", "live"];
  const seconds = (Date.now() - loopStart) / 1000;
  const round = Math.floor(seconds / (names.length * each));
  const t = seconds - round * names.length * each;
  const now = names[Math.floor(t / each)]!;
  const since = (name: string) => t - names.indexOf(name) * each; // seconds since that part began
  const commitOf = (n: number) => (0xd20d20d20d20 + n * 0x1234567891).toString(16).slice(-12);

  const jobs = [job("check", "dev", now === "dev" ? "running" : "passed", t, each, [["Lint", "passed", 1], now === "dev" ? ["Build", "running", Math.max(0, t - 1)] : ["Build", "passed", 2]])];
  if (now === "dev") jobs.push(job("uat", "uat", "waiting", 0, 0));
  else if (now === "uat") jobs.push(job("uat", "uat", "running", since("uat"), 0, [["Start both versions", "passed", 1], ["Does this version work?", "running", Math.max(0, since("uat") - 1)], ["Can we still go back to the last one?", "waiting", 0]]));
  else jobs.push(job("uat", "uat", "passed", since("uat"), each, [["Start both versions", "passed", 1], ["Does this version work?", "passed", 1], ["Can we still go back to the last one?", "passed", 1]]));

  const merged = since("ship") >= 0;
  const live = now === "live";
  const o = overview(three(), { history: [] });
  o.router.running = { new: { commit: commitOf(live ? round : round - 1), port: 3005 }, old: { commit: commitOf(live ? round - 1 : round - 2), port: 3002 } };
  const runs: Run[] = [];
  if (since("Build") >= 0) {
    const takes: [string, number][] = [["Build", each], ["Check each feature", each], ["Canary", each * 3], ["Switch visitors", each]];
    const age = since("Build");
    let from = 0;
    const begun = takes.filter(([, s]) => (from += s) - s <= age);
    const r = run(commitOf(round), "Show the last five plays (#20)", live ? "shipped" : "running", age, begun, live ? "passed" : "running");
    runs.push({ ...r, id: `loop-${r.commit}` });
  }
  const out = /^\d+$/.test(now) ? inCanary(o, { commit: commitOf(round), share: Number(now) }) : o;
  return {
    overview: out, runs,
    changes: {
      seconds_ago: 1,
      changes: [
        change(20, "Show the last five plays", "last-plays", "standard", 0, { jobs, why: ["standard  used by games, scoring  src/lib/plays.ts"], ...(merged ? mergedAs(commitOf(round), since("ship")) : {}) }),
        change(17, "Add a page for each team", "team-page", "standard", 250, { jobs: [...devJobs(seconds + 240), uatRunning(Math.round(seconds + 52))], why: ["standard  adds /teams/[id]  src/app/teams/[id]/page.tsx"] }),
      ],
    },
  };
}

const pipelines: Record<string, () => Pipeline> = {
  "demo-pipeline": mockup,
  "demo-pipeline-ready": readyOnes,
  "demo-pipeline-stale": () => {
    const p = mockup();
    return { ...p, changes: { ...p.changes, problem: "Couldn't ask GitHub. Try: gh auth status" } };
  },
  "demo-pipeline-long": longOnes,
  "demo-loop-pipeline": pipelineLoop,
};

/** coming is what most apps have on GitHub: one that's merged as the newest version, one in UAT, and one that failed. */
const coming = (): Changes => ({
  seconds_ago: 6,
  changes: [
    change(9, "Bump the npm group", "dependabot/npm", "standard", 140, { author: "dependabot[bot]", jobs: [...devJobs(240), uatRunning(52)] }),
    change(6, "Show team colors on the scoring page", "team-colors", "quick", 500, { ...mergedAs("c91d07ae52b4", 500), jobs: [...devJobs(900), uatSkipped(730)] }),
    change(7, "Bump typescript to 7", "dependabot/typescript", "standard", 5400, {
      author: "dependabot[bot]", jobs: [job("check", "dev", "failed", 5600, 50, [["Lint", "passed", 6], ["Build", "failed", 44]]), uatSkipped(5500)],
    }),
  ],
});
const noChanges = ["demo-pipeline-empty", "demo-overview-empty", "demo-empty", "demo-quiet", "demo-loop-canary", "demo-hub-down", "demo-no-router"];

// ---- Traffic ----

const noise = (a: number, b: number) => {
  const x = Math.sin(a * 12.9898 + b * 78.233) * 43758.5453;
  return x - Math.floor(x);
};
/** between says how much of a minute falls inside a stretch of time, from 0 to 1. */
const between = (minute: number, from: number, to: number) => Math.max(0, Math.min(minute + 60000, to) - Math.max(minute, from)) / 60000;

/** traffic makes up an hour that fits what the app's other answers say. Asking again gives the same numbers. */
function traffic(app: string): Minute[] {
  const o = apps[app]?.();
  if (!o || app === "demo-overview-empty" || o.router.features.length === 0) return [];
  const now = Date.now();
  const silent = now - o.seconds_ago * 1000;
  const downSince = Math.max(loopStart, now) - 4 * 60000; // for a copy that's down
  const { new_up, old_up } = o.router;
  const canaries = runs(app).flatMap((r) => {
    const s = r.steps.find((s) => s.name === "Canary");
    return s ? [{ from: Date.parse(s.started), to: s.finished.startsWith("0001") ? now : Date.parse(s.finished) }] : [];
  });
  const newest = Math.floor(now / 60000) * 60000 - 60000;
  const list: Minute[] = [];
  for (let at = newest - 59 * 60000; at <= newest; at += 60000) {
    const since = Math.round((at - Math.floor(loopStart / 60000) * 60000) / 60000);
    if (at > silent || (since >= -51 && since <= -49)) continue; // the router was off
    const m: Minute = { at: new Date(at).toISOString(), new: { visits: 0, errors: 0 }, old: { visits: 0, errors: 0 }, canary: { visits: 0, errors: 0 }, nobody: { visits: 0, errors: 0 }, features: {} };
    const wave = (key: number) => 0.72 + Math.sin(at / 540000 + key) * 0.14 + noise(at / 60000, key) * 0.28;
    const down = at >= downSince;
    o.router.features.forEach((f, i) => {
      // An app that's down has no visits now, but it had some.
      const usual = f.visits || (!new_up && !old_up ? 130 : 0);
      const visits = Math.round(usual * wave(i));
      if (!visits) return;
      const pinned = o.pins.find((p) => p.feature === f.name);
      const since = pinned ? Date.parse(pinned.at.replace(" ", "T") + "Z") : Infinity;
      let onOld = pinned ? between(at, since, Infinity) : !new_up && old_up && down ? 1 : 0;
      let failing = pinned?.reason.startsWith("auto") ? between(at, since - 70000, since) * 0.5 : 0;
      if (app === "demo-loop" && f.name === "scoring" && at > loopStart) {
        onOld = (loopParts.back - loopParts.old) / loopLength;
        failing = (loopParts.old - loopParts.fails) / loopLength;
      }
      if (f.trouble || f.switching) failing = at > now - 7 * 60000 ? f.errors / f.visits : 0;
      let errors = Math.round(visits * failing) + (noise(at / 60000, i + 50) > 0.97 ? 1 : 0);
      if (!new_up && !old_up && down) {
        m.nobody.visits += visits;
        m.nobody.errors += visits;
        errors = visits;
      } else {
        const old = Math.round(visits * onOld);
        const canary = pinned ? 0 : Math.round((visits - old) * 0.25 * canaries.reduce((sum, c) => sum + between(at, c.from, c.to), 0));
        m.old.visits += old;
        m.canary.visits += canary;
        m.new.visits += visits - old - canary;
        m[onOld === 1 ? "old" : "new"].errors += errors;
      }
      m.features[f.name] = { visits, errors };
    });
    list.push(m);
  }
  return list;
}

const apps: Record<string, () => Overview | null> = {
  ...Object.fromEntries(Object.entries(pipelines).map(([name, make]) => [name, () => make().overview])),
  "demo-pipeline-empty": () => calm(),
  "demo-overview-empty": () => overview(quiet(), { history: [] }), // the router just started
  "demo-calm": calm,
  "demo-moving": () => overview(with_(three(), "scoring", { errors: 24, switching: true }), { history: yesterday }),
  "demo-old": scoringOnOld,
  "demo-new-down": () => overview(three(), { newUp: false, history: yesterday }),
  "demo-many": () => overview(many(), { pins: [pin("reports", "waiting for the new export format", 90000), pin("organizationmembershipinvitations", "auto: 5 of 26 visits failed")] }),
  "demo-old-down": () => overview(with_(three(), "scoring", { visits: 3 }), { oldUp: false, pins: [pin("scoring")] }),
  "demo-old-down-unused": () => overview(three(), { oldUp: false }),
  "demo-both-down": () => overview(quiet(), { newUp: false, oldUp: false }),
  "demo-person": () => overview(withLogin({ errors: 31, trouble: "31 of 40 visits failed. It's shared, so Theseus won't switch it" })),
  "demo-person-old": () => overview(with_(three(), "scoring", { visits: 22, errors: 20, trouble: "20 of 22 visits failed on old, and there's nowhere else to send people" }), { pins: [pin("scoring")] }),
  "demo-person-many": () => overview(many().map((f, i) => (i % 4 ? f : { ...f, visits: 50, errors: 40, trouble: "It fails on old too, so switching won't help" }))),
  "demo-quiet": () => overview(quiet(), { history: [] }),
  "demo-router-silent": () => overview(three(), { age: 54625, pins: [pin("scoring")] }),
  "demo-empty": () => {
    const o = overview([], { newUp: false, oldUp: false });
    o.router.running = { new: { commit: "unknown", port: 3001 }, old: { commit: "unknown", port: 3002 } };
    return o;
  },
  "demo-no-router": () => null,
  "demo-runs": calm,
  "demo-run-running": calm,
  "demo-run-blocked": calm,
  "demo-run-failed": calm,
  "demo-run-stopped": calm,
  // Goes round every 30 seconds: fine, failing, moved to Old, back on New.
  "demo-loop": () => rollbackLoop(),
  "demo-canary": () => inCanary(calm()),
  "demo-canary-failing": () => inCanary(calm(), { features: [feature("games", 29, 29), feature("home", 33)] }),
  "demo-canary-old": () => inCanary(scoringOnOld(), { features: [feature("games", 29), feature("home", 33)] }),
  "demo-canary-other": () => inCanary(calm(), { features: [feature("games", 29), feature("home", 33), feature("other", 11, 9)] }),
  "demo-canary-down": () => inCanary(calm(), { up: false, features: [feature("games", 12, 9), feature("home", 14, 11)] }),
  // Goes round every 45 seconds: a release that gets through its canary, then one that doesn't.
  "demo-loop-canary": () => canaryLoop().overview,
  // New goes down and comes back every 12 seconds, with 25 features.
  "demo-loop-down": () => overview(many(), { newUp: ((Date.now() - loopStart) / 1000) % 12 < 6 }),
};

/** run makes a ship that started ago seconds ago. steps are seconds, and the last one gets last. */
function run(commit: string, title: string, status: string, ago: number, steps: [string, number][], last = "passed"): Run {
  const at = (s: number) => new Date(Date.now() - ago * 1000 + s * 1000).toISOString();
  const going = status === "running";
  let t = 0;
  const list = steps.map(([name, seconds], i) => {
    const end = i === steps.length - 1;
    const step = { name, status: end ? last : "passed", started: at(t), finished: end && last === "running" ? "0001-01-01T00:00:00Z" : at(t + seconds) };
    t += seconds;
    return step;
  });
  return { id: `${status}-${commit}`, commit, title, status, started: at(0), finished: going ? "0001-01-01T00:00:00Z" : at(t), steps: list, switched: [] };
}

const allSteps: [string, number][] = [["Ask GitHub", 2], ["Build", 13], ["Start the new copy", 1], ["Check each feature", 3], ["Canary", 30], ["Switch visitors", 2], ["Stop the spare copy", 5], ["Delete old images", 1]];

// Docker's progress, about like the real thing.
const buildLines = Array.from({ length: 3200 }, (_, i) =>
  i % 40 === 0 ? `#${6 + i / 40} [build ${1 + i / 40}/80] RUN npm run part-${i / 40}` : `#${6 + Math.floor(i / 40)} ${(i / 10).toFixed(1)} compiled src/pages/page-${i}.tsx`,
);
const outputs: Record<string, string> = {
  "Ask GitHub": 'c91d07ae52b4 is on main, waiting for "check" to pass\n"check" passed\n',
  Build: `(the start was cut)\n${buildLines.join("\n")}\n#90 naming to docker.io/library/demo done\n`,
  "Start the new copy": "starting it on port 3003, no visitors yet\n/ answers, so it's healthy\n",
  "Check each feature": "games: 200\nhome: 200\nscoring: 200\n",
  Canary: " 5%  21 visits, 0 failed\n25%  62 visits, 0 failed\n50%  118 visits, 0 failed\n",
  "Switch visitors": "new is healthy, so it becomes old\nshipped: new is c91d07ae52b4\n",
  "Stop the spare copy": "stopped 93b1c2baf12e\n",
  "Delete old images": "deleted 93b1c2baf12e\n",
};
const failures: Record<string, string> = {
  "Ask GitHub": "GitHub doesn't have commit c91d07ae52b4 or branch main. Push and merge it first\n",
  "Start the new copy":
    "starting it on port 3003, no visitors yet\n\x1b[31mError: Cannot find module './scores'\x1b[0m\n    at Module._resolveFilename (node:internal/modules/cjs/loader:1212:15)\n<img src=x onerror=alert(1)> is only text here\nit didn't answer on / within 60s\n",
  Canary: " 5%  21 visits, 0 failed\n25%  62 visits, 29 failed\nnot shipped, and everyone is back on the version from before: stopped at 25% of visitors: games failed 29 of 29 visits\n",
};
const withOutput = (r: Run): Run => ({
  ...r,
  steps: r.steps.map((s) => ({ ...s, output: s.output ?? (s.status === "failed" ? failures[s.name] : outputs[s.name]) })),
});

/** liveRun ships for 76 seconds, again and again. */
function liveRun(back = 0): Run {
  const length = 90;
  const seconds = (Date.now() - loopStart) / 1000;
  const cycle = Math.floor(seconds / length) - back;
  const t = back ? length : seconds % length;
  const steps: [string, number][] = [["Ask GitHub", 2], ["Build", 35], ["Start the new copy", 4], ["Check each feature", 9], ["Canary", 15], ["Switch visitors", 5], ["Stop the spare copy", 5], ["Delete old images", 1]];
  const begin = loopStart + cycle * length * 1000;
  const at = (s: number) => new Date(begin + s * 1000).toISOString();
  let from = 0;
  const list: Run["steps"] = [];
  for (const [name, takes] of steps) {
    if (t < from) break;
    const done = t >= from + takes;
    const lines = name === "Build" ? buildLines : outputs[name]!.trimEnd().split("\n");
    const shown = done ? lines : lines.slice(0, Math.ceil(((t - from) / takes) * lines.length));
    list.push({ name, status: done ? "passed" : "running", started: at(from), finished: done ? at(from + takes) : "0001-01-01T00:00:00Z", output: shown.join("\n") + "\n" });
    from += takes;
  }
  const over = t >= 76;
  return { id: `live-${cycle}`, commit: "c91d07ae52b4", title: "Show team colors on the scoring page (#6)", status: over ? "shipped" : "running", started: at(0), finished: over ? at(76) : "0001-01-01T00:00:00Z", steps: list, switched: [] };
}

/** manyRuns has every status, long titles and features that went back. */
function manyRuns(): Run[] {
  const kinds: [string, number, string][] = [["shipped", 8, "passed"], ["failed", 3, "failed"], ["shipped", 8, "passed"], ["blocked", 1, "failed"], ["stopped", 2, "running"]];
  return Array.from({ length: 49 }, (_, i) => {
    const [status, steps, last] = kinds[i % kinds.length]!;
    const commit = (0xa458f5000157 + i * 0x1234567891).toString(16).slice(0, 12);
    const r = run(commit, i % 6 === 1 ? longTitle : `Change number ${49 - i} (#${149 - i})`, status, 3000 + i * 9000, allSteps.slice(0, steps), last);
    if (i === 0) r.switched = [pin("scoring", undefined, 2000)];
    if (i === 5) r.unchecked = "GitHub was down, and the home page was broken";
    if (i === 2) r.switched = [pin("scoring", "auto: 5 of 26 visits failed", 20000), pin("reports", "waiting for the new export format", 19000)];
    return r;
  });
}

function runs(app: string): Run[] {
  if (pipelines[app]) return pipelines[app]().runs;
  if (app === "demo-runs") return manyRuns();
  if (app === "demo-loop-canary") return canaryLoop().runs;
  if (["demo-quiet", "demo-empty", "demo-overview-empty"].includes(app)) return [];
  const shipped = [
    run("3282b41ef367", app === "demo-many" ? longTitle : "Remove the map that theseus start makes by itself (#5)", "shipped", 2460, allSteps),
    run("a458f5000157", "Only ship merged commits that passed (#4)", "shipped", 50500, allSteps),
  ];
  const next = (status: string, steps: number, last: string, ago = 40) =>
    run("c91d07ae52b4", "Show team colors on the scoring page (#6)", status, ago, allSteps.slice(0, steps), last);
  switch (app) {
    case "demo-run-running":
      return [liveRun(), liveRun(1), ...shipped];
    case "demo-canary":
    case "demo-canary-failing":
    case "demo-canary-old":
    case "demo-canary-down":
    case "demo-canary-other":
      return [next("running", 5, "running", 200), ...shipped];
    case "demo-run-blocked":
      return [next("blocked", 1, "failed"), ...shipped];
    case "demo-run-failed":
      return [next("failed", 3, "failed"), ...shipped];
    case "demo-run-stopped":
      return [next("stopped", 2, "running"), ...shipped];
    default:
      return shipped;
  }
}

export function demoApps(): Plugin {
  let firstAsk = 0;
  let lastAsk = 0;
  return {
    name: "theseus-demo-apps",
    apply: "serve",
    configureServer(server) {
      server.middlewares.use((req, res, next) => {
        const url = ((req as { url?: string }).url ?? "").split("?")[0]!; // the full type needs @types/node
        if (url === "/demo") {
          res.setHeader("Content-Type", "text/html; charset=utf-8");
          const names = [...Object.keys(apps), "demo-hub-down", "demo-hub-drops"];
          res.end(`<h1>Test data</h1><ul>${names.map((n) => `<li><a href="/apps/${n}${n.includes("pipeline") ? "/pipeline" : ""}">${n}</a></li>`).join("")}</ul>`);
          return;
        }
        const [, app, what, id] = /^\/v1\/services\/(demo-[a-z-]+)\/(overview|runs|changes|traffic)(?:\/([^/]+))?$/.exec(url) ?? [];
        if (!app) return next();

        const reply = (status: number, body: string) => {
          res.statusCode = status;
          res.setHeader("Content-Type", status === 200 ? "application/json" : "text/plain");
          res.end(body);
        };
        if (app === "demo-hub-down") return reply(500, "");
        if (app === "demo-hub-drops") {
          // Answers for 5 seconds, then stops. Close the page for 15 seconds to start again.
          const now = Date.now();
          if (now - lastAsk > 15000) firstAsk = now;
          lastAsk = now;
          return now - firstAsk < 5000 ? reply(200, JSON.stringify(what === "runs" ? [] : what === "changes" ? mockup().changes : what === "traffic" ? traffic("demo-calm") : calm())) : reply(500, "");
        }
        if (id) {
          const one = runs(app).find((r) => r.id === decodeURIComponent(id));
          // Like the hub: one run has output but not what was switched, and the list is the other way round.
          return one ? reply(200, JSON.stringify({ ...withOutput(one), switched: undefined })) : reply(404, "no such run");
        }
        if (what === "runs") return reply(200, JSON.stringify(runs(app).map((r) => ({ ...r, steps: r.steps.map((s) => ({ ...s, output: undefined })) }))));
        if (what === "changes") {
          const list = pipelines[app]?.().changes ?? (noChanges.includes(app) ? undefined : coming());
          return list ? reply(200, JSON.stringify(list)) : reply(404, "nobody has asked GitHub about this app yet");
        }
        if (what === "traffic") return reply(200, JSON.stringify(traffic(app)));
        const o = apps[app]?.();
        return o ? reply(200, JSON.stringify(o)) : reply(404, "no router has connected for this service yet");
      });
    },
  };
}
