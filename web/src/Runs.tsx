import { useCallback, useEffect, useState, useSyncExternalStore } from "react";
import { getRun, getRuns, NotFound, type Run, type SwitchEvent } from "./api.ts";
import { Shell } from "./App.tsx";
import { Output } from "./Output.tsx";
import { firstStep, movedText } from "./output.ts";
import { Alerts, lostAfter, runsWait } from "./Overview.tsx";
import { marks, pinnedBecause, runWord, shortCommit, stepStatus, took } from "./state.ts";
import { duration, hubTime, stamp } from "./time.ts";
import { usePoll } from "./usePoll.ts";

// A run's link is /apps/:app/runs#id, so the hub only has to serve one page.
export const watchHash = (changed: () => void) => {
  addEventListener("hashchange", changed);
  return () => removeEventListener("hashchange", changed);
};
export const readHash = () => location.hash.slice(1);

export function Runs({ app }: { app: string }) {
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
  const now = lost ? list.dataAt : Date.now();

  return (
    <Shell app={app} page="runs">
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
          <ol className="run-list">
            {shown.map((r) => (
              <li key={r.id}>
                <RunLink run={r} current={r.id === id} now={now} />
              </li>
            ))}
          </ol>
        </section>
        {id && <Detail key={id} app={app} id={id} switched={runs.find((r) => r.id === id)?.switched ?? []} />}
      </div>
    </Shell>
  );
}

function Status({ run }: { run: Run }) {
  return (
    <span className="status">
      <span className={`mark ${run.status}`} aria-hidden="true">
        {marks[run.status] ?? "?"}
      </span>{" "}
      {runWord(run)}
    </span>
  );
}

function RunLink({ run, current, now }: { run: Run; current: boolean; now: number }) {
  const seconds = took(run, run, now);
  const at = hubTime(run.started);
  return (
    <a href={`#${run.id}`} aria-current={current ? "true" : undefined}>
      <span className="title" title={run.title}>
        {run.title || shortCommit(run.commit)}
      </span>
      <time className="soft num" dateTime={at.toISOString()} title={at.toLocaleString()}>
        {stamp(at)}
      </time>
      <span>
        <Status run={run} /> <span className="mono soft">{shortCommit(run.commit)}</span>
      </span>
      <span className="soft num">{seconds === undefined ? "" : duration(seconds)}</span>
      {run.switched.length > 0 && <span className="on old wide">{movedText(run.switched)}</span>}
    </a>
  );
}

const detailWait = (last?: Run) => (last?.status === "running" ? 1000 : 10000);

/** Pick is the step you're reading. Without one, the page follows the run. */
interface Pick {
  step: number;
  byScroll: boolean; // you only scrolled up, so scrolling back down follows again
}

function Detail({ app, id, switched }: { app: string; id: string; switched: SwitchEvent[] }) {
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
        <h2 id="run">
          <Status run={run} />
          <span className="soft">
            {stamp(at)}
            {seconds !== undefined && `, ${duration(seconds)}`}
          </span>
        </h2>
        <div className="release">
          <div className="full">{run.title}</div>
          <span className="mono soft">{run.commit}</span>
        </div>
        {switched.length > 0 && (
          <ul className="switched">
            {switched.map((e, i) => (
              <li key={i}>
                <b>{e.feature} moved to old</b> <span>{pinnedBecause(e)}</span>
                <time className="soft" dateTime={hubTime(e.at).toISOString()}>
                  {stamp(hubTime(e.at))}
                </time>
              </li>
            ))}
          </ul>
        )}
        {run.steps.length === 0 && <p className="line soft">No steps yet</p>}
        <ol className="steps pick">
          {run.steps.map((s, i) => {
            const status = stepStatus(s, run);
            const length = took(s, run, now);
            // Picking the running step means following it.
            const choose = () => setPick(going && s.status === "running" ? undefined : { step: i, byScroll: false });
            return (
              <li key={i}>
                <button type="button" aria-pressed={i === step} onClick={choose}>
                  <span className={`mark ${status}`} aria-hidden="true">
                    {marks[status] ?? "?"}
                  </span>
                  <span>
                    {s.name}
                    <span className="unseen">, {status}</span>
                  </span>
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
