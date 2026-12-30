import { useEffect, type ReactNode } from "react";
import { Alerts, Overview } from "./Overview.tsx";

/** App picks the page from the address: /apps/:app or /apps/:app/runs. */
export function App() {
  const [, apps, name, page, ...rest] = location.pathname.replace(/\/$/, "").split("/");
  if (apps !== "apps" || !name || rest.length > 0 || (page !== undefined && page !== "runs")) {
    return (
      <main>
        <h1 className="unseen">Theseus</h1>
        <Alerts list={[{ bad: true, title: "No app in this address.", text: "Use /apps/name" }]} />
      </main>
    );
  }
  const app = safeDecode(name);
  return page === "runs" ? (
    <Shell app={app} page="runs">
      <Alerts list={[{ bad: false, title: "Runs isn't built yet.", text: "" }]} />
    </Shell>
  ) : (
    <Overview app={app} />
  );
}

function safeDecode(text: string): string {
  try {
    return decodeURIComponent(text);
  } catch {
    return text;
  }
}

/** Shell is the bar at the top of every page. */
export function Shell({ app, page, status, children }: { app: string; page: "overview" | "runs"; status?: ReactNode; children: ReactNode }) {
  const home = `/apps/${encodeURIComponent(app)}`;
  useEffect(() => {
    document.title = `${app}${page === "runs" ? " runs" : ""} · Theseus`;
  }, [app, page]);

  return (
    <>
      <header className="top">
        <h1 title={app}>{app}</h1>
        <nav aria-label="Pages">
          <a href={home} aria-current={page === "overview" ? "page" : undefined}>
            Overview
          </a>
          <a href={`${home}/runs`} aria-current={page === "runs" ? "page" : undefined}>
            Runs
          </a>
        </nav>
        {import.meta.env.DEV && app.startsWith("demo-") && <span className="demo">
            Test<span> data</span>
          </span>}
        <span className="right">{status}</span>
      </header>
      <main>{children}</main>
    </>
  );
}
