import { useEffect, type ReactNode } from "react";
import { Alerts, Overview } from "./Overview.tsx";
import { Pipeline } from "./Pipeline.tsx";
import { Runs } from "./Runs.tsx";

/** App picks the page from the address: /apps/:app, /apps/:app/pipeline or /apps/:app/runs. */
export function App() {
  const [, apps, name, page, ...rest] = location.pathname.replace(/\/$/, "").split("/");
  if (apps !== "apps" || !name || rest.length > 0 || (page !== undefined && page !== "pipeline" && page !== "runs")) {
    return (
      <main>
        <h1 className="unseen">Theseus</h1>
        <Alerts list={[{ bad: true, title: "No app in this address.", text: "Use /apps/name" }]} />
      </main>
    );
  }
  const app = safeDecode(name);
  if (page === "pipeline") return <Pipeline app={app} />;
  return page === "runs" ? <Runs app={app} /> : <Overview app={app} />;
}

function safeDecode(text: string): string {
  try {
    return decodeURIComponent(text);
  } catch {
    return text;
  }
}

/** Shell is the bar at the top of every page. */
export function Shell({ app, page, status, children }: { app: string; page: "overview" | "pipeline" | "runs"; status?: ReactNode; children: ReactNode }) {
  const home = `/apps/${encodeURIComponent(app)}`;
  useEffect(() => {
    document.title = `${app}${page === "overview" ? "" : ` ${page}`} · Theseus`;
  }, [app, page]);

  return (
    <>
      <header className="top">
        <h1 title={app}>{app}</h1>
        <nav aria-label="Pages">
          <a href={home} aria-current={page === "overview" ? "page" : undefined}>
            Overview
          </a>
          <a href={`${home}/pipeline`} aria-current={page === "pipeline" ? "page" : undefined}>
            Pipeline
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
