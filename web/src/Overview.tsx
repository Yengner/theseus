import { getOverview, getRuns, NotFound, type Overview as OverviewData, type Run } from "./api.ts";
import { Shell } from "./App.tsx";
import { Copies } from "./Copies.tsx";
import { Features } from "./Features.tsx";
import { activity, alerts, runWord, shortCommit, stepStatus, took, view, type Alert, type Happening } from "./state.ts";
import { clock, short } from "./time.ts";
import { usePoll } from "./usePoll.ts";

const lostAfter = 5; // seconds without an answer, so one slow reply doesn't raise an alarm

const overviewWait = (_last?: OverviewData) => 2000;
const runsWait = (last?: Run[]) => (last?.[0]?.status === "running" ? 2000 : 5000);

export function Overview({ app }: { app: string }) {
  const hub = usePoll(getOverview, app, overviewWait);
  const runs = usePoll(getRuns, app, runsWait);

  if (!hub.data) {
    const list: Alert[] = !hub.error
      ? []
      : hub.error instanceof NotFound
        ? [{ bad: true, title: "No router has reported.", text: `Nothing is known about ${app}.` }]
        : [{ bad: true, title: "Hub is not answering.", text: "Trying again." }];
    return (
      <Shell app={app} page="overview" status={hub.error ? undefined : "Loading"}>
        <Alerts list={list} />
      </Shell>
    );
  }

  const waited = Math.max(0, (Date.now() - hub.dataAt) / 1000);
  const v = view(hub.data, runs.data, waited, !!hub.error && waited > lostAfter);
  const status = (
    <>
      <i className={v.stale ? "dot unknown" : "dot up"} />
      Router, {short(v.routerAge)} ago
    </>
  );

  return (
    <Shell app={app} page="overview" status={status}>
      <Alerts list={alerts(v)} />
      <div className="grid">
        <div className="col">
          <Copies v={v} />
          <Features v={v} />
        </div>
        <div className="col">
          <Release run={runs.data?.[0]} loading={!runs.data && !runs.error} failed={!!runs.error} />
          <Activity list={activity(hub.data.history, runs.data ?? [])} />
        </div>
      </div>
    </Shell>
  );
}

export function Alerts({ list }: { list: Alert[] }) {
  return (
    <div role="status">
      {list.map((a) => (
        <div className={a.bad ? "alert bad-alert" : "alert"} key={a.title}>
          <b>{a.title}</b>
          <span>
            {a.text}
            {a.ago !== undefined && <span aria-hidden="true"> {short(a.ago)} ago</span>}
          </span>
        </div>
      ))}
    </div>
  );
}

const marks: Record<string, string> = { passed: "✓", failed: "✕", stopped: "–", running: "●" };

function Release({ run, loading, failed }: { run?: Run; loading: boolean; failed: boolean }) {
  return (
    <section className="panel" aria-labelledby="release">
      <h2>
        <span id="release">Latest release</span> {run && <span className="soft">{runWord(run)}</span>}
      </h2>
      {failed && <p className="line bad">Can't load runs</p>}
      {!run && !failed && <p className="line soft">{loading ? "Loading" : "No runs"}</p>}
      {run && (
        <>
          <div className="release">
            <div className="message" title={run.title}>
              {run.title}
            </div>
            <span className="mono soft" title={run.commit}>
              {shortCommit(run.commit)}
            </span>
          </div>
          <ol className="steps">
            {run.steps.map((s, i) => {
              const status = stepStatus(s, run);
              const seconds = took(s, run);
              return (
                <li key={i}>
                  <span className={`mark ${status}`} aria-hidden="true">
                    {marks[status] ?? "?"}
                  </span>
                  <span>
                    {s.name}
                    <span className="unseen">, {status}</span>
                  </span>
                  <span className="soft num">{seconds === undefined ? "" : seconds < 60 ? `${seconds}s` : `${Math.floor(seconds / 60)}m ${seconds % 60}s`}</span>
                </li>
              );
            })}
          </ol>
        </>
      )}
    </section>
  );
}

function Activity({ list }: { list: Happening[] }) {
  return (
    <section className="panel" aria-labelledby="activity">
      <h2 id="activity">Activity</h2>
      {list.length === 0 && <p className="line soft">None</p>}
      <ol className="events">
        {list.map((h) => (
          <li key={h.key}>
            <time className="soft" dateTime={h.at.toISOString()} title={h.at.toLocaleString()}>
              {clock(h.at)}
            </time>
            <div>
              {h.title}
              <p className="message soft" title={h.text}>{h.text}</p>
            </div>
          </li>
        ))}
      </ol>
    </section>
  );
}
