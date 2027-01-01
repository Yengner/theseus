import { useLayoutEffect, useRef, useState } from "react";
import type { CanaryCopy, Copy, Health, View } from "./state.ts";
import { shortCommit } from "./state.ts";
import { short } from "./time.ts";

const healthWord: Record<Health, string> = { up: "Healthy", down: "Down", unknown: "Unknown" };

const rowHeight = 58; // these two match .copy and #copies in styles.css
const rowGap = 8;
const widest = 22; // px, when every visit goes to one copy
const leaveTime = 600; // ms, the same as the transitions in styles.css

/** Copies shows the router and one row for each running copy. */
export function Copies({ v }: { v: View }) {
  const list = useRef<HTMLUListElement>(null);
  const { canary, open } = useCanary(v.canary, list);
  return (
    <section className="panel" aria-labelledby="copies">
      <h2 id="copies">
        Running copies{" "}
        <span className="soft">
          {v.visits.toLocaleString()} {v.visits === 1 ? "visit" : "visits"} in the {v.stale ? "last report" : "last minute"}
        </span>
      </h2>
      <div className="map">
        <div className="router">Router</div>
        <Wires copies={v.copies} canary={canary} open={open} />
        <ul className="copies" ref={list}>
          {canary && <CanaryRow c={canary} open={open} />}
          {v.copies.map((c) => (
            <CopyRow key={c.id} c={c} />
          ))}
        </ul>
      </div>
    </section>
  );
}

/**
 * useCanary keeps the last canary on the page while its row closes, and opens a new one from nothing.
 * One that's there when the page loads is simply there.
 */
function useCanary(now: CanaryCopy | undefined, list: React.RefObject<HTMLElement | null>) {
  const here = !!now;
  const last = useRef(now);
  const [stage, setStage] = useState<"none" | "open" | "closing">(here ? "open" : "none");

  useLayoutEffect(() => {
    if (now) last.current = now;
  });
  useLayoutEffect(() => {
    if (here) {
      list.current?.getBoundingClientRect(); // makes the browser see the closed row first
      setStage("open");
      return;
    }
    setStage((s) => (s === "none" ? s : "closing"));
    const timer = window.setTimeout(() => setStage("none"), leaveTime);
    return () => clearTimeout(timer);
  }, [here, list]);

  return { canary: now ?? (stage === "none" ? undefined : last.current), open: here && stage === "open" };
}

function CanaryRow({ c, open }: { c: CanaryCopy; open: boolean }) {
  const seen = `${c.visits.toLocaleString()} ${c.visits === 1 ? "visit" : "visits"}, ${c.errors.toLocaleString()} failed at this step`;
  return (
    <li className={open ? "copy canary" : "copy canary closed"} aria-hidden={!open}>
      <span className="role">Canary</span>
      <div className="what">
        <div className="title" title={seen}>
          {seen}
        </div>
        <span className="mono soft" title={c.commit}>
          {shortCommit(c.commit)} :{c.port}
        </span>
      </div>
      <span className="health">
        <i className={`dot ${c.health}`} />
        {healthWord[c.health]}
      </span>
      <div className="num">
        <div className="share">{c.share}%</div>
        <span className="soft">of visitors</span>
      </div>
    </li>
  );
}

function CopyRow({ c }: { c: Copy }) {
  const facts = [
    c.commit && shortCommit(c.commit),
    c.port > 0 && `:${c.port}`,
    c.liveAt && `${short((Date.now() - c.liveAt.getTime()) / 1000)} ago`,
  ].filter(Boolean);
  return (
    <li className={`copy ${c.id}`}>
      <span className="role">{c.name}</span>
      <div className="what">
        {c.title && (
          <div className="title" title={c.title}>
            {c.title}
          </div>
        )}
        <span className="mono soft" title={c.commit}>
          {facts.join(" ")}
        </span>
      </div>
      <span className="health">
        <i className={`dot ${c.health}`} />
        {healthWord[c.health]}
      </span>
      <div className="num">
        <div className="share">{c.percent === undefined ? "–" : `${c.percent}%`}</div>
        <span className="soft">{c.visits.toLocaleString()}/min</span>
      </div>
    </li>
  );
}

/** Wires draws one line per copy. Its thickness is that copy's part of the traffic. */
function Wires({ copies, canary, open }: { copies: Copy[]; canary?: CanaryCopy; open: boolean }) {
  const lines: { id: string; part: number; row: number }[] = copies.map((c, i) => ({ id: c.id, part: c.part, row: open ? i + 1 : i }));
  if (canary) lines.unshift({ id: "canary", part: open ? canary.share / 100 : 0, row: 0 });

  const height = (copies.length + (open ? 1 : 0)) * (rowHeight + rowGap) - rowGap;
  let y = (height - lines.reduce((sum, l) => sum + l.part, 0) * widest) / 2;
  return (
    <svg className="wires" style={{ height }} aria-hidden="true">
      {lines.map(({ id, part, row }) => {
        const width = part * widest;
        const from = y + width / 2;
        const closed = id === "canary" && !open;
        const to = closed ? 0 : row * (rowHeight + rowGap) + rowHeight / 2;
        y += width;
        const d = `M0 ${from} C55 ${from} 55 ${to} 110 ${to}`;
        return (
          <path
            key={id}
            className={width || closed ? id : "idle"}
            style={{ d: `path("${d}")`, strokeWidth: closed ? 0 : width ? Math.max(2, width) : 1.5, opacity: closed ? 0 : undefined } as React.CSSProperties}
            d={d}
          />
        );
      })}
    </svg>
  );
}
