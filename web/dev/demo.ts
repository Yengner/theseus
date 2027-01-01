// Test data for apps called demo-*. Only the development server loads this file,
// so none of it can reach the build. Every other app goes to the real hub.

import type { Plugin } from "vite";
import type { Canary, Feature, Overview, Run, SwitchEvent } from "../src/api.ts";

const utc = (ago: number) => new Date(Date.now() - ago * 1000).toISOString().slice(0, 19).replace("T", " ");

const feature = (name: string, visits: number, errors = 0, more: Partial<Feature> = {}): Feature => ({
  name, shared: false, visits, errors, ...more,
});
const pin = (name: string, reason = "auto: 24 of 24 visits failed", ago = 95): SwitchEvent => ({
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

const apps: Record<string, () => Overview | null> = {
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
  // Goes round every 20 seconds: fine, failing, moved to old, back on new.
  "demo-loop": () => {
    const t = ((Date.now() - loopStart) / 1000) % 20;
    if (t < 4 || t >= 16) return calm();
    return t < 8 ? overview(with_(three(), "scoring", { errors: 24, switching: true }), { history: yesterday }) : scoringOnOld();
  },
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

const allSteps: [string, number][] = [["Ask GitHub", 2], ["Build", 13], ["Start the new copy", 1], ["Check each feature", 3], ["Canary", 30], ["Switch visitors", 2], ["Stop the spare copy", 5]];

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

/** liveRun ships for 75 seconds, again and again. */
function liveRun(back = 0): Run {
  const length = 90;
  const seconds = (Date.now() - loopStart) / 1000;
  const cycle = Math.floor(seconds / length) - back;
  const t = back ? length : seconds % length;
  const steps: [string, number][] = [["Ask GitHub", 2], ["Build", 35], ["Start the new copy", 4], ["Check each feature", 9], ["Canary", 15], ["Switch visitors", 5], ["Stop the spare copy", 5]];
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
  const over = t >= 75;
  return { id: `live-${cycle}`, commit: "c91d07ae52b4", title: "Show team colors on the scoring page (#6)", status: over ? "shipped" : "running", started: at(0), finished: over ? at(75) : "0001-01-01T00:00:00Z", steps: list, switched: [] };
}

/** manyRuns has every status, long titles and features that went back. */
function manyRuns(): Run[] {
  const kinds: [string, number, string][] = [["shipped", 7, "passed"], ["failed", 3, "failed"], ["shipped", 7, "passed"], ["blocked", 1, "failed"], ["stopped", 2, "running"]];
  return Array.from({ length: 49 }, (_, i) => {
    const [status, steps, last] = kinds[i % kinds.length]!;
    const commit = (0xa458f5000157 + i * 0x1234567891).toString(16).slice(0, 12);
    const r = run(commit, i % 6 === 1 ? longTitle : `Change number ${49 - i} (#${149 - i})`, status, 3000 + i * 9000, allSteps.slice(0, steps), last);
    if (i === 0) r.switched = [pin("scoring", undefined, 2000)];
    if (i === 2) r.switched = [pin("scoring", "auto: 5 of 26 visits failed", 20000), pin("reports", "waiting for the new export format", 19000)];
    return r;
  });
}

function runs(app: string): Run[] {
  if (app === "demo-runs") return manyRuns();
  if (app === "demo-loop-canary") return canaryLoop().runs;
  if (app === "demo-quiet" || app === "demo-empty") return [];
  const shipped = [
    run("3282b41ef367", app === "demo-many" ? longTitle : "Remove the map that theseus start makes by itself (#5)", "shipped", 3900, allSteps),
    run("a458f5000157", "Only ship merged commits that passed (#4)", "shipped", 50500, allSteps),
  ];
  const next = (status: string, steps: number, last: string) =>
    run("c91d07ae52b4", "Show team colors on the scoring page (#6)", status, 40, allSteps.slice(0, steps), last);
  switch (app) {
    case "demo-run-running":
      return [liveRun(), liveRun(1), ...shipped];
    case "demo-canary":
    case "demo-canary-failing":
    case "demo-canary-old":
    case "demo-canary-down":
    case "demo-canary-other":
      return [next("running", 5, "running"), ...shipped];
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
          res.end(`<h1>Test data</h1><ul>${names.map((n) => `<li><a href="/apps/${n}">${n}</a></li>`).join("")}</ul>`);
          return;
        }
        const [, app, what, id] = /^\/v1\/services\/(demo-[a-z-]+)\/(overview|runs)(?:\/([^/]+))?$/.exec(url) ?? [];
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
          return now - firstAsk < 5000 ? reply(200, JSON.stringify(what === "runs" ? [] : calm())) : reply(500, "");
        }
        if (id) {
          const one = runs(app).find((r) => r.id === decodeURIComponent(id));
          // Like the hub: one run has output but not what was switched, and the list is the other way round.
          return one ? reply(200, JSON.stringify({ ...withOutput(one), switched: undefined })) : reply(404, "no such run");
        }
        if (what === "runs") return reply(200, JSON.stringify(runs(app).map((r) => ({ ...r, steps: r.steps.map((s) => ({ ...s, output: undefined })) }))));
        const o = apps[app]?.();
        return o ? reply(200, JSON.stringify(o)) : reply(404, "no router has connected for this service yet");
      });
    },
  };
}
