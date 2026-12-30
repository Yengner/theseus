// Test data for apps called demo-*. Only the development server loads this file,
// so none of it can reach the build. Every other app goes to the real hub.

import type { Plugin } from "vite";
import type { Feature, Overview, Run, SwitchEvent } from "../src/api.ts";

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
  return { id: `${ago}-${commit}`, commit, title, status, started: at(0), finished: going ? "0001-01-01T00:00:00Z" : at(t), steps: list, switched: [] };
}

const allSteps: [string, number][] = [["Ask GitHub", 2], ["Build", 13], ["Start the new copy", 1], ["Switch visitors", 2], ["Stop the spare copy", 5]];
const loopRunStart = Date.now() - 9000;

function runs(app: string): Run[] {
  if (app === "demo-quiet" || app === "demo-empty") return [];
  const shipped = [
    run("3282b41ef367", app === "demo-many" ? longTitle : "Remove the map that theseus start makes by itself (#5)", "shipped", 3900, allSteps),
    run("a458f5000157", "Only ship merged commits that passed (#4)", "shipped", 50500, allSteps),
  ];
  const next = (status: string, steps: number, last: string) =>
    run("c91d07ae52b4", "Show team colors on the scoring page (#6)", status, 40, allSteps.slice(0, steps), last);
  switch (app) {
    case "demo-run-running":
      return [run("c91d07ae52b4", "Show team colors on the scoring page (#6)", "running", (Date.now() - loopRunStart) / 1000, allSteps.slice(0, 2), "running"), ...shipped];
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
        const [, app, what] = /^\/v1\/services\/(demo-[a-z-]+)\/(overview|runs)$/.exec(url) ?? [];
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
        if (what === "runs") return reply(200, JSON.stringify(runs(app)));
        const o = apps[app]?.();
        return o ? reply(200, JSON.stringify(o)) : reply(404, "no router has connected for this service yet");
      });
    },
  };
}
