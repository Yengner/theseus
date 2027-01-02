import { memo, useRef, useState, type CSSProperties, type KeyboardEvent, type PointerEvent, type ReactNode } from "react";
import { answered, axisTop, failedPart, minuteText, plotHeight, sparkOf, type Column } from "./state.ts";
import { stamp } from "./time.ts";

/** Spark is a feature's last hour. It has its own scale, because the busiest feature would flatten the others. */
export const Spark = memo(function Spark({ name, hour }: { name: string; hour: Column[] }) {
  const { ticks, text } = sparkOf(name, hour);
  return (
    <span className="spark" role="img" aria-label={text} title={text}>
      {ticks.map((t, i) => (
        <i key={i} className={t.off ? "off" : undefined} style={{ "--h": `${t.fine}%`, "--e": `${t.failed}%` } as CSSProperties} />
      ))}
    </span>
  );
});

/** Traffic shows who answered each minute, and what failed below it. */
export function Traffic({ hour, canary, none }: { hour?: Column[]; canary: boolean; none: string }) {
  const [asTable, setAsTable] = useState(false);
  const some = (key: "canary" | "nobody") => !!hour?.some((c) => c[key] > 0);
  const empty = !hour || hour.every((c) => c.off);
  return (
    <section className="panel" aria-labelledby="minutes">
      <h2>
        <span id="minutes">Visits each minute</span>
        {!empty && (
          <>
            <span className="legend">
              <span className="old">Old</span>
              <span className="new">New</span>
              {(canary || some("canary")) && <span className="canary">Canary</span>}
              {some("nobody") && <span className="nobody">No copy up</span>}
            </span>
            <button type="button" aria-pressed={asTable} onClick={() => setAsTable(!asTable)}>
              Table
            </button>
          </>
        )}
      </h2>
      {empty ? <p className="line soft">{none}</p> : asTable ? <MinuteTable hour={hour} /> : <Chart hour={hour} />}
    </section>
  );
}

const parts = ["nobody", "canary", "new", "old"] as const; // from the top down

function Chart({ hour }: { hour: Column[] }) {
  const plot = useRef<HTMLDivElement>(null);
  const [picked, setPicked] = useState<number>(); // a time, so it stays on its minute when the chart moves on
  const index = hour.findIndex((c) => c.at === picked);
  const open = hour[index];

  const top = axisTop(Math.max(...hour.map(answered)));

  const pick = (i: number) => setPicked(hour[Math.min(hour.length - 1, Math.max(0, i))]!.at);
  function point(e: PointerEvent) {
    const box = plot.current!.getBoundingClientRect();
    pick(Math.floor(((e.clientX - box.left) / box.width) * hour.length));
  }
  function press(e: KeyboardEvent) {
    const at = index < 0 ? hour.length : index;
    const to: Record<string, number> = { ArrowLeft: at - 1, ArrowDown: at - 1, ArrowRight: at + 1, ArrowUp: at + 1, PageDown: at - 10, PageUp: at + 10, Home: 0, End: hour.length - 1 };
    if (e.key === "Escape") setPicked(undefined);
    else if (e.key in to) pick(to[e.key]!);
    else return;
    e.preventDefault();
  }

  const shown = open ?? hour.at(-1)!;
  return (
    <div
      className="chart"
      role="slider"
      tabIndex={0}
      aria-label="Visits each minute, for the last hour"
      aria-valuemin={1}
      aria-valuemax={hour.length}
      aria-valuenow={(index < 0 ? hour.length - 1 : index) + 1}
      aria-valuetext={inWords(shown)}
      onPointerMove={point}
      onPointerDown={point}
      onPointerLeave={(e) => e.pointerType === "mouse" && setPicked(undefined)}
      onBlur={() => setPicked(undefined)}
      onKeyDown={press}
    >
      <div className="plot" ref={plot} style={{ height: plotHeight }}>
        {[top, top / 2, 0].map((n) => (
          <Rule key={n} at={100 - (n / top) * 100} text={n.toLocaleString()} />
        ))}
        {hour.map((c, i) => (
          <div key={c.at} className={`minute ${c.off ? "off" : ""} ${i === index ? "picked" : ""}`}>
            {parts.map((id) => c[id] > 0 && <b key={id} className={id} style={{ height: `${(c[id] / top) * 100}%` }} />)}
            {/* A dash says something happened in this minute, and the tooltip says what. */}
            {c.marks.length > 0 && <span className={`event to-${c.marks.at(-1)!.kind}`} />}
          </div>
        ))}
      </div>
      <p className="legend worked">
        <span className="fine">Worked</span>
        <span className="failures">Failed</span>
      </p>
      <div className="plot fails">
        <Rule at={0} text="100%" />
        <Rule at={100} text="0" />
        {hour.map((c, i) => {
          const part = failedPart(c);
          return (
            <div key={c.at} className={`minute ${c.off ? "off" : ""} ${i === index ? "picked" : ""}`}>
              {part !== undefined && part < 100 && <b className="fine" />}
              {!!part && <b className="failures" style={{ height: `${part}%` }} />}
            </div>
          );
        })}
      </div>
      <div className="hours soft">
        <span>{stamp(new Date(hour[0]!.at))}</span>
        <span>{stamp(new Date(hour[20]!.at))}</span>
        <span>{stamp(new Date(hour[40]!.at))}</span>
        <span>now</span>
      </div>
      {open && <Tip c={open} part={(index + 0.5) / hour.length} />}
    </div>
  );
}

const Rule = ({ at, text }: { at: number; text: string }) => (
  <>
    <span className="lab" style={{ top: `${at}%` }}>
      {text}
    </span>
    <span className="grid-line" style={{ top: `${at}%` }} />
  </>
);

function Tip({ c, part }: { c: Column; part: number }) {
  // It stands beside the minute, on the side with more room, so it never covers it.
  const style = part > 0.5 ? { right: `calc(${(1 - part) * 100}% + 14px)` } : { left: `calc(${part * 100}% + 14px)` };
  return (
    <div className="tip-room" aria-hidden="true">
      <div className="tip" style={style}>
        <b>{stamp(new Date(c.at))}</b>
        {c.off ? (
          <p className="soft">The router was off</p>
        ) : (
          minuteText(c).map(([name, count]) => (
            <div key={name}>
              <span className="soft">{name}</span>
              <span className={name === "Failed" && count ? "bad" : undefined}>{count.toLocaleString()}</span>
            </div>
          ))
        )}
        {c.marks.map((m, i) => (
          <p key={i}>{m.text}</p>
        ))}
      </div>
    </div>
  );
}

function inWords(c: Column): string {
  const counts = c.off ? "the router was off" : minuteText(c).map(([name, count]) => `${name} ${count.toLocaleString()}`).join(", ");
  return [`${stamp(new Date(c.at))}: ${counts}`, ...c.marks.map((m) => m.text)].join(". ");
}

function MinuteTable({ hour }: { hour: Column[] }) {
  const head = (name: string): ReactNode => (
    <th scope="col" className="num">
      {name}
    </th>
  );
  const nobody = hour.some((c) => c.nobody);
  const canary = hour.some((c) => c.canary);
  return (
    <div className="minutes" tabIndex={0} role="region" aria-labelledby="minutes">
      <table>
        <thead>
          <tr>
            <th scope="col">Time</th>
            {head("Old")}
            {head("New")}
            {canary && head("Canary")}
            {nobody && head("No copy up")}
            {head("Failed")}
          </tr>
        </thead>
        <tbody>
          {hour.toReversed().map((c) => (
            <tr key={c.at} className={c.off ? "off" : undefined}>
              <th scope="row">
                {stamp(new Date(c.at))}
                {c.marks.map((m, i) => (
                  <span key={i} className="soft">
                    {m.text}
                  </span>
                ))}
              </th>
              {c.off ? (
                <td className="soft num" colSpan={3 + Number(canary) + Number(nobody)}>
                  The router was off
                </td>
              ) : (
                <>
                  <td className="num">{c.old.toLocaleString()}</td>
                  <td className="num">{c.new.toLocaleString()}</td>
                  {canary && <td className="num">{c.canary.toLocaleString()}</td>}
                  {nobody && <td className="num">{c.nobody.toLocaleString()}</td>}
                  <td className={c.failed ? "num bad" : "num"}>{c.failed.toLocaleString()}</td>
                </>
              )}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
