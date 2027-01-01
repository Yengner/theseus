import { Fragment, useEffect, useRef, useSyncExternalStore } from "react";
import { getPipeline, NotFound } from "./api.ts";
import { Shell } from "./App.tsx";
import { Alerts } from "./Overview.tsx";
import { readHash, watchHash } from "./Runs.tsx";
import { changeView, jobWord, marks, newestFirst, pipelineWait, sourceOf, view, type Alert, type ChangeView, type Env, type Gate, type Line } from "./state.ts";
import { duration, hubTime, isUnset, short } from "./time.ts";
import { usePoll } from "./usePoll.ts";

const lostAfter = 15; // seconds without an answer. This page asks less often than the others

export function Pipeline({ app }: { app: string }) {
  const hub = usePoll(getPipeline, app, pipelineWait);
  const hash = useSyncExternalStore(watchHash, readHash);
  const { data, dataAt } = hub;
  const goodAt = useRef<number>(undefined);
  if (data && !data.github.problem) goodAt.current = dataAt - data.github.seconds_ago * 1000;

  // Without a link, open the newest change and keep it, so another one can't take over what you're reading.
  const list = newestFirst(data?.github.changes ?? []);
  const newest = list[0]?.number;
  useEffect(() => {
    if (!hash && newest !== undefined) location.replace(`#${newest}`);
  }, [hash, newest]);

  if (!data) {
    const alerts: Alert[] = !hub.error
      ? []
      : hub.error instanceof NotFound
        ? [{ bad: false, title: "Theseus hasn't asked GitHub yet.", text: "Run theseus start in this app's folder." }]
        : [{ bad: true, title: "Hub is not answering.", text: "Trying again." }];
    return (
      <Shell app={app} page="pipeline" status={hub.error ? undefined : "Loading"}>
        <Alerts list={alerts} />
      </Shell>
    );
  }

  const now = Date.now();
  const waited = Math.max(0, (now - dataAt) / 1000);
  const lost = !!hub.error && waited > lostAfter;
  const source = sourceOf(data.github, waited, now, goodAt.current);
  const v = data.overview && view(data.overview, data.runs, waited, lost);
  const times = { github: source.old ? undefined : lost ? dataAt : now, hub: lost ? dataAt : now };
  const all = list.map((c) => changeView(c, data, v, times));
  const open = all.find((c) => String(c.change.number) === hash);
  const alerts: Alert[] = lost ? [{ bad: true, title: "Hub is not answering.", text: "Last answer", ago: waited }] : source.alert ? [source.alert] : [];

  const status = (
    <>
      <i className={source.old || lost ? "dot unknown" : "dot"} />
      GitHub, {short(data.github.seconds_ago + waited)} ago
    </>
  );

  return (
    <Shell app={app} page="pipeline" status={status}>
      <Alerts list={alerts} />
      <div className="pipeline">
        <section className="panel" aria-labelledby="changes">
          <h2>
            <span id="changes">Changes</span> <span className="soft">{all.length}</span>
          </h2>
          {all.length === 0 && <p className="line soft">No pull requests</p>}
          <ol className="change-list">
            {all.map((c) => (
              <li key={c.change.number}>
                <ChangeLink c={c} current={c === open} now={now} />
              </li>
            ))}
          </ol>
        </section>
        {open ? (
          <Detail key={open.change.number} c={open} app={app} />
        ) : (
          hash && (
            <section className="panel">
              <p className="line soft">This pull request isn't in the list</p>
            </section>
          )
        )}
      </div>
    </Shell>
  );
}

function ChangeLink({ c: { change, dev, uat, prod }, current, now }: { c: ChangeView; current: boolean; now: number }) {
  const at = isUnset(change.updated) ? undefined : hubTime(change.updated);
  const ago = at && (now - at.getTime()) / 1000;
  return (
    <a href={`#${change.number}`} aria-current={current ? "true" : undefined}>
      <span className="row">
        <span className="name" title={change.title}>
          {change.title}
        </span>
        {at && (
          <time className="soft num" dateTime={at.toISOString()} title={at.toLocaleString()}>
            {ago! < 60 ? "now" : short(ago!)}
          </time>
        )}
      </span>
      <span className="mini" role="img" aria-label={`DEV ${dev.word}, UAT ${uat.word}, PROD ${prod.word}`}>
        <i className={dev.state} />
        <i className={uat.state} />
        <i className={prod.state} />
      </span>
      <span className="row soft">
        <span>
          #{change.number}
          {change.lane && `, ${change.lane}`}
        </span>
        {prod.state === "ready" && <b className="call">{prod.word}</b>}
      </span>
    </a>
  );
}

function Detail({ c, app }: { c: ChangeView; app: string }) {
  const { change } = c;
  return (
    <div className="col">
      <section className="panel" aria-labelledby="change">
        <div className="head">
          <h2 id="change">{change.title}</h2>
          <p>
            <a href={change.url}>#{change.number} on GitHub</a>
            <span className="mono">{change.branch}</span>
            <span>{change.author}</span>
          </p>
        </div>
        {c.noWayBack && <p className="alert bad-alert">The last version breaks on this change's database. If this shipped, a rollback wouldn't work.</p>}
        {c.wentBack.map((text, i) => (
          <p className="alert" key={i}>
            {text}
          </p>
        ))}
        <div className="track">
          <EnvBox name="DEV" env={c.dev} />
          <GateMark gate={c.laneGate} />
          <EnvBox name="UAT" env={c.uat} />
          <GateMark gate={c.mergeGate} />
          <EnvBox name="PROD" env={c.prod} link={c.prod.run && `/apps/${encodeURIComponent(app)}/runs#${c.prod.run}`} />
        </div>
      </section>
      {c.why.length > 0 && (
        <section className="panel" aria-labelledby="why">
          <h2 id="why">Why {change.lane}</h2>
          <ul className="why-list">
            {c.why.map((w, i) => (
              <li key={i}>
                <span className="lane">{w.lane}</span>
                <span>{w.reason}</span>
                {w.file && <span className="mono soft">{w.file}</span>}
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  );
}

function EnvBox({ name, env, link }: { name: string; env: Env; link?: string }) {
  // A single job with steps needs no heading of its own, so its link goes on the word.
  const alone = env.jobs.length === 1 && env.jobs[0]!.steps.length > 0;
  const href = link || (alone && env.jobs[0]!.url);
  return (
    <section className={`env ${env.state}`} aria-label={name}>
      <header>
        <h3>{name}</h3>
        {href ? (
          <a className="word" href={href}>
            {env.word}
            <span className="unseen">, {link ? "see the run" : "see it on GitHub"}</span>
          </a>
        ) : (
          <span className="word">{env.word}</span>
        )}
        {env.seconds !== undefined && <span className="soft num">{duration(env.seconds)}</span>}
      </header>
      {env.note && <p className="note">{env.note}</p>}
      {env.shares && (
        <ol className="shares" aria-label="Visitors on the canary">
          {env.shares.map((s) => (
            <li key={s.percent} className={s.at} aria-current={s.at === "now" ? "step" : undefined}>
              {s.percent}%{s.at === "done" && <span className="unseen">, done</span>}
            </li>
          ))}
        </ol>
      )}
      {env.jobs.map((j, i) => (
        <div className="job" key={i}>
          {!alone && (
            <div>
              <LineParts line={j} href={j.url} />
            </div>
          )}
          {j.steps.length > 0 && <Steps list={j.steps} />}
        </div>
      ))}
      {env.steps.length > 0 && (
        <div className="job">
          <Steps list={env.steps} />
        </div>
      )}
    </section>
  );
}

function Steps({ list }: { list: Line[] }) {
  return (
    <ul>
      {list.map((s, i) => (
        <li key={i} className={s.status}>
          <LineParts line={s} />
        </li>
      ))}
    </ul>
  );
}

function LineParts({ line, href }: { line: Line; href?: string }) {
  return (
    <Fragment>
      <span className={`mark ${line.status}`} aria-hidden="true">
        {marks[line.status] ?? "?"}
      </span>
      <span>
        {href ? <a href={href}>{line.name}</a> : line.name}
        <span className="unseen">, {jobWord(line.status)}</span>
      </span>
      <span className="num">{line.seconds === undefined ? "" : duration(line.seconds)}</span>
    </Fragment>
  );
}

const gateMarks: Record<Gate["state"], [string, string]> = {
  open: ["✓", "open"], shut: ["✕", "shut"], skip: ["–", "skipped"], you: ["!", "waiting for a person"], wait: ["○", "not open yet"],
};

function GateMark({ gate }: { gate: Gate }) {
  const [mark, word] = gateMarks[gate.state];
  return (
    <div className={`gate ${gate.state}`} role="group" aria-label="Gate">
      <div className="lock" aria-hidden="true">
        <span>{mark}</span>
      </div>
      <b>{gate.title}</b>
      {gate.text && <small>{gate.text}</small>}
      <span className="unseen">{word}</span>
    </div>
  );
}
