import { useCallback, useEffect, useState, useSyncExternalStore, type CSSProperties } from "react";
import { getOverview, getRun, getRuns, NotFound, type Overview, type Run, type SwitchEvent } from "./api.ts";
import { Shell } from "./App.tsx";
import { Output } from "./Output.tsx";
import { firstStep, movedText } from "./output.ts";
import { Alerts, lostAfter, RouterStatus, runsWait } from "./Overview.tsx";
import { endedAt, marks, runWord, shortCommit, stepStatus, took, view, wentBack, wentWrong } from "./state.ts";
import { duration, hubTime, stamp } from "./time.ts";
import { usePoll } from "./usePoll.ts";

// A run's link is /apps/:app/runs#id, so the hub only has to serve one page.
export const watchHash = (changed: () => void) => {
  addEventListener("hashchange", changed);
  return () => removeEventListener("hashchange", changed);
};
export const readHash = () => location.hash.slice(1);

const routerWait = (_last?: Overview) => 5000;
const routerLostAfter = 12; // seconds, because this page asks less often

export function Runs({ app }: { app: string }) {
  const router = usePoll(getOverview, app, routerWait);
  const list = usePoll(getRuns, app, runsWait);
  const [status, setStatus] = useState("");
  const id = useSyncExternalStore(watchHash, readHash);
  const newest = list.data?.[0]?.id;

  // Without a link, open the newest run and keep it, so a new ship can't take over what you're reading.
  useEffect(() => {
    if (!id && newest) location.replace(`#${newest}`);
  }, [id, newest]);

  const runs = list.data ?? [];
  const waited = (Date.now() - list.dataAt) / 1000;
  const lost = !!list.error && (!list.data || waited > lostAfter);
  const counts = new Map<string, number>();
  for (const r of runs) counts.set(r.status, (counts.get(r.status) ?? 0) + 1);
  if (status && !counts.has(status)) counts.set(status, 0);
  const shown = runs.filter((r) => !status || r.status === status);

  const silent = (Date.now() - router.dataAt) / 1000;
  const v = router.data && view(router.data, [], silent, !!router.error && silent > routerLostAfter);
  const most = Math.max(1, ...runs.map((r) => r.steps.length));

  return (
    <Shell app={app} page="runs" status={v && <RouterStatus v={v} />}>
      <Alerts
        list={lost ? [{ bad: true, title: "Hub is not answering.", text: list.data ? "Last answer" : "Trying again.", ago: list.data && waited }] : []}
      />
      <div className="runs">
        <section className="panel" aria-labelledby="runs">
          <h2>
            <span id="runs">Runs</span> {list.data && <span className="soft">{runs.length}</span>}
            <select aria-label="Filter by status" value={status} onChange={(e) => setStatus(e.target.value)}>
              <option value="">All</option>
              {[...counts].map(([s, n]) => (
                <option key={s} value={s}>
                  {runWord({ status: s })} ({n})
                </option>
              ))}
            </select>
          </h2>
          {shown.length === 0 && <p className="line soft">{list.data ? (runs.length ? "No match" : "No runs") : lost ? "Can't load runs" : "Loading"}</p>}
          <ol className="change-list">
            {shown.map((r) => (
              <li key={r.id}>
                <RunLink run={r} current={r.id === id} most={most} />
              </li>
            ))}
          </ol>
        </section>
        {id && <Detail key={id} app={app} id={id} most={most} switched={runs.find((r) => r.id === id)?.switched ?? []} />}
      </div>
    </Shell>
  );
}

/** RunLink has one small bar for each step. Every run uses the same width for a step, so one that stopped early is shorter. */
function RunLink({ run, current, most }: { run: Run; current: boolean; most: number }) {
  const at = hubTime(run.started);
  return (
    <a href={`#${run.id}`} aria-current={current ? "true" : undefined}>
      <span className="row">
        <span className="name" title={run.title}>
          {run.title || shortCommit(run.commit)}
        </span>
        <time className="soft num" dateTime={at.toISOString()} title={at.toLocaleString()}>
          {stamp(at)}
        </time>
      </span>
      <span className="mini" aria-hidden="true" style={{ gridTemplateColumns: `repeat(${most}, 1fr)` }}>
        {run.steps.map((s, i) => (
          <i key={i} className={stepStatus(s, run)} />
        ))}
      </span>
      <span className="soft">{endedAt(run)}</span>
      {run.unchecked && <span className="on old">Not checked with GitHub</span>}
      {run.switched.length > 0 && <span className="on old">{movedText(run.switched)}</span>}
    </a>
  );
}

const detailWait = (last?: Run) => (last?.status === "running" ? 1000 : 10000);

/** Pick is the step you're reading. Without one, the page follows the run. */
interface Pick {
  step: number;
  byScroll: boolean; // you only scrolled up, so scrolling back down follows again
}

function Detail({ app, id, switched, most }: { app: string; id: string; switched: SwitchEvent[]; most: number }) {
  const ask = useCallback((name: string, signal: AbortSignal) => getRun(name, id, signal), [id]);
  const { data: run, dataAt, error } = usePoll(ask, app, detailWait);
  const [pick, setPick] = useState<Pick>();

  if (!run) {
    const text = error instanceof NotFound ? "No run with this ID" : error ? "Can't load this run" : "Loading";
    return (
      <section className="panel">
        <p className={error ? "line bad" : "line soft"}>{text}</p>
      </section>
    );
  }

  const going = run.status === "running";
  const now = error ? dataAt : Date.now();
  const seconds = took(run, run, now);
  const at = hubTime(run.started);
  const step = pick?.step ?? firstStep(run);
  const open = run.steps[step];

  return (
    <div className="col">
      <section className="panel" aria-labelledby="run">
        <div className="head">
          <h2 id="run" className="full">
            {run.title || shortCommit(run.commit)}
          </h2>
          <p>
            <span className={wentWrong(run) ? "bad" : undefined}>{endedAt(run)}</span>
            <span className="mono" title={run.commit}>
              {shortCommit(run.commit)}
            </span>
            <span>
              {stamp(at)}
              {seconds !== undefined && (going ? `, ${duration(seconds)} so far` : `, took ${duration(seconds)}`)}
            </span>
          </p>
        </div>
        {run.unchecked && <p className="alert">Not checked with GitHub: {run.unchecked}</p>}
        {wentBack(switched).map((text, i) => (
          <p className="alert" key={i}>
            {text}
          </p>
        ))}
        {run.steps.length === 0 && <p className="line soft">No steps yet</p>}
        <ol className="rail" style={{ "--n": Math.max(most, run.steps.length) } as CSSProperties}>
          {run.steps.map((s, i) => {
            const status = stepStatus(s, run);
            const length = took(s, run, now);
            // Picking the running step means following it.
            const choose = () => setPick(going && s.status === "running" ? undefined : { step: i, byScroll: false });
            return (
              <li key={i}>
                <button type="button" className={status} aria-pressed={i === step} onClick={choose}>
                  <i aria-hidden="true">{marks[status] ?? "?"}</i>
                  <b>
                    {s.name}
                    <span className="unseen">, {status}</span>
                  </b>
                  <span className="soft num">{length === undefined ? "" : duration(length)}</span>
                </button>
              </li>
            );
          })}
        </ol>
      </section>
      {open && (
        <Output
          step={step}
          name={open.name}
          raw={open.output ?? ""}
          startAtEnd={stepStatus(open, run) !== "passed"}
          live={going}
          following={going && !pick}
          onHold={(byScroll) => setPick({ step, byScroll })}
          onBottom={() => {
            if (pick?.byScroll && open.status === "running") setPick(undefined);
          }}
          onFollow={() => setPick(undefined)}
        />
      )}
    </div>
  );
}
