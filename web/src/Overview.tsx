import { useMemo } from "react";
import { getChanges, getOverview, getRuns, getTraffic, NotFound, type Changes, type Minute, type Overview as OverviewData, type Run } from "./api.ts";
import { Shell } from "./App.tsx";
import { Board } from "./Board.tsx";
import { activity, changeView, comingNext, headline, hourOf, marksOf, newestFirst, otherAlerts, releaseNote, releaseShares, runWord, shortCommit, sourceOf, view, type Alert, type Happening, type Next, type Share, type View } from "./state.ts";
import { clock, short } from "./time.ts";
import { Traffic } from "./Traffic.tsx";
import { usePoll } from "./usePoll.ts";

export const lostAfter = 5; // seconds without an answer, so one slow reply doesn't raise an alarm

const overviewWait = (_last?: OverviewData) => 2000;
export const runsWait = (last?: Run[]) => (last?.[0]?.status === "running" ? 2000 : 5000);
const changesWait = (_last?: Changes) => 10000;
const trafficWait = (_last?: Minute[]) => 15000;

export function Overview({ app }: { app: string }) {
  const hub = usePoll(getOverview, app, overviewWait);
  const runs = usePoll(getRuns, app, runsWait);
  const changes = usePoll(getChanges, app, changesWait);
  const traffic = usePoll(getTraffic, app, trafficWait);

  const history = hub.data?.history;
  const marks = useMemo(() => marksOf(runs.data ?? [], history ?? []), [runs.data, history]);
  const hour = useMemo(() => traffic.data?.length ? hourOf(traffic.data, traffic.dataAt, marks) : undefined, [traffic.data, traffic.dataAt, marks]);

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

  const now = Date.now();
  const waited = Math.max(0, (now - hub.dataAt) / 1000);
  const v = view(hub.data, runs.data, waited, !!hub.error && waited > lostAfter);
  const title = headline(v, app);
  const home = `/apps/${encodeURIComponent(app)}`;

  const github = changes.data && sourceOf(changes.data, Math.max(0, (now - changes.dataAt) / 1000), now);
  const next = changes.data
    ? comingNext(newestFirst(changes.data.changes).map((c) => changeView(c, { github: changes.data!, runs: runs.data, overview: hub.data }, v, {})))
    : [];
  const none = !traffic.data
    ? traffic.error
      ? "Can't load visits"
      : "Loading"
    : v.stale
      ? "The router was off for the whole hour."
      : "No full minute yet. The router sends each one when it's over.";

  return (
    <Shell app={app} page="overview" status={<RouterStatus v={v} />}>
      <Alerts list={otherAlerts(v, title)} />
      <div className="col">
        <Board v={v} title={title} hour={hour} />
        <div className="below">
          <div className="col">
            <Traffic hour={hour} marks={marks} canary={!!v.canary} none={none} />
            <Activity list={activity(hub.data.history, runs.data ?? [])} />
          </div>
          <div className="col">
            {next.length > 0 && <ComingNext list={next} home={home} old={!!github?.old || !!changes.error} />}
            <Release run={runs.data?.[0]} v={v} now={runs.error ? runs.dataAt : now} home={home} problem={runs.error ? "Can't load runs" : runs.data ? "No runs" : "Loading"} />
          </div>
        </div>
      </div>
    </Shell>
  );
}

export const RouterStatus = ({ v }: { v: View }) => (
  <>
    <i className={v.stale ? "dot unknown" : "dot"} />
    Router, {short(v.routerAge)} ago
  </>
);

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

/** Shares is how far a canary got. */
export function Shares({ list }: { list: Share[] }) {
  return (
    <ol className="shares" aria-label="Visitors on the canary">
      {list.map((s) => (
        <li key={s.percent} className={s.at} aria-current={s.at === "now" ? "step" : undefined}>
          {s.percent}%{s.at === "done" && <span className="unseen">, done</span>}
        </li>
      ))}
    </ol>
  );
}

function ComingNext({ list, home, old }: { list: Next[]; home: string; old: boolean }) {
  return (
    <section className="panel" aria-labelledby="next">
      <h2>
        <span id="next">Coming next</span> {old && <span className="soft">May be out of date</span>}
        <a className="more" href={`${home}/pipeline`}>
          Pipeline
        </a>
      </h2>
      <ol className="change-list">
        {list.map(({ view: { change, dev, uat, prod }, word, ready }) => (
          <li key={change.number}>
            <a href={`${home}/pipeline#${change.number}`}>
              <span className="row">
                <span className="name" title={change.title}>
                  {change.title}
                </span>
                <span className={ready ? "word call" : "word soft"}>{word}</span>
              </span>
              <span className="mini" aria-hidden="true">
                <i className={dev.state} />
                <i className={uat.state} />
                <i className={prod.state} />
              </span>
            </a>
          </li>
        ))}
      </ol>
    </section>
  );
}

function Release({ run, v, now, home, problem }: { run?: Run; v: View; now: number; home: string; problem: string }) {
  const shares = run && releaseShares(run, v);
  return (
    <section className="panel" aria-labelledby="release">
      <h2>
        <span id="release">Latest release</span> {run && <span className="soft">{runWord(run)}</span>}
        <a className="more" href={`${home}/runs`}>
          Runs
        </a>
      </h2>
      {run ? (
        <div className="release">
          <a className="message" href={`${home}/runs#${run.id}`} title={run.title}>
            {run.title || shortCommit(run.commit)}
          </a>
          <span className="mono soft" title={run.commit}>
            {shortCommit(run.commit)}
          </span>
          {shares && <Shares list={shares} />}
          <p className="soft now-step">{releaseNote(run, v, now)}</p>
        </div>
      ) : (
        <p className="line soft">{problem}</p>
      )}
    </section>
  );
}

function Activity({ list }: { list: Happening[] }) {
  return (
    <section className="panel" aria-labelledby="activity">
      <h2 id="activity">Activity</h2>
      {list.length === 0 && <p className="line soft">None</p>}
      <ol className="time-line">
        {list.map((h) => (
          <li key={h.key} className={h.to}>
            <time className="soft" dateTime={h.at.toISOString()} title={h.at.toLocaleString()}>
              {clock(h.at)}
            </time>
            <i aria-hidden="true" />
            <div>
              {h.title}
              <p className="message soft" title={h.text}>
                {h.text}
              </p>
            </div>
          </li>
        ))}
      </ol>
    </section>
  );
}
