import { useLayoutEffect, useRef, useState } from "react";
import { inOrder, shortCommit, spotOf, type CanaryCopy, type Cell, type Column, type Copy, type CopyId, type FeatureView, type Headline, type Health, type Spot, type View } from "./state.ts";
import { Spark } from "./Traffic.tsx";
import { short } from "./time.ts";

const healthWord: Record<Health, string> = { up: "Healthy", down: "Down", unknown: "Unknown" };
const names = { old: "Old", new: "New", canary: "Canary" };

const filterAbove = 8; // features
const slideTime = 700; // ms
const leaveTime = 600; // ms, the same as the transitions of .canary in styles.css

/** Board has a column for each version and a row for each feature. A rollback is a feature sliding left. */
export function Board({ v, title, hour }: { v: View; title: Headline; hour?: Column[] }) {
  const [filter, setFilter] = useState("");
  const board = useRef<HTMLDivElement>(null);
  const many = v.features.length > filterAbove;
  const matches = (name: string) => !many || name.toLowerCase().includes(filter.trim().toLowerCase());
  const shown = inOrder(v.features).filter((f) => matches(f.name));
  const { canary, cells, open } = useCanary(v, board);
  const other = canary && matches("other") ? cells.get("other") : undefined;
  useSlide(board, shown);

  const copy = (id: CopyId) => v.copies.find((c) => c.id === id)!;
  const canaryClass = open ? "canary" : "canary closed";
  return (
    <section className="panel" aria-labelledby="now">
      <div className="head">
        <div className="row">
          <div>
            <h2 id="now">{title.text}</h2>
            <p>
              <span>
                {v.visits.toLocaleString()} {v.visits === 1 ? "visit" : "visits"} in the {v.stale ? "last report" : "last minute"}
              </span>
              <span>
                {v.features.length} {v.features.length === 1 ? "feature" : "features"}
              </span>
              {title.note && <span className="bad">{title.note}</span>}
            </p>
          </div>
          {many && <input type="search" placeholder="Filter features" aria-label="Filter features" value={filter} onChange={(e) => setFilter(e.target.value)} />}
        </div>
      </div>
      <div className={open ? "board trial" : "board"} ref={board} role="table" aria-label="Which version serves each feature">
        <div className="feature" role="row">
          <div className="corner" role="columnheader">
            Feature
          </div>
          <CopyHead c={copy("old")} />
          <CopyHead c={copy("new")} />
          {canary && <CanaryHead c={canary} className={canaryClass} />}
          <div className="corner hour" role="columnheader">
            Last hour
          </div>
        </div>
        {shown.map((f) => (
          <div className="feature" role="row" key={f.name} data-feature={f.name}>
            <div className="name" role="rowheader">
              <span>{f.name}</span>
              {f.shared && <span className="tag">shared</span>}
            </div>
            <Slot column="old" spot={spotOf(f, "old", v)} />
            <Slot column="new" spot={spotOf(f, "new", v)} />
            {canary && <Slot column="canary" className={canaryClass} spot={spotOf({ ...f, canary: f.canary ?? cells.get(f.name) }, "canary", v)} />}
            <div className="hour" role="cell">
              {hour && <Spark name={f.name} hour={hour} />}
            </div>
          </div>
        ))}
        {other && (
          // The router counts these only for the canary, so nobody knows how they do on New and Old.
          <div className="feature" role="row">
            <div className="name" role="rowheader">
              <span>other</span>
            </div>
            <Slot column="old" spot={{ kind: "empty" }} />
            <Slot column="new" spot={{ kind: "empty" }} />
            <Slot column="canary" className={canaryClass} spot={{ kind: "trying", ...other }} />
            <div className="hour" role="cell">
              {hour && <Spark name="other" hour={hour} />}
            </div>
          </div>
        )}
      </div>
      {shown.length === 0 && !other && <p className="line soft">{v.features.length ? "No match" : "No features reported"}</p>}
    </section>
  );
}

function CopyHead({ c }: { c: Copy }) {
  const facts = [
    c.commit && shortCommit(c.commit),
    c.port > 0 && `:${c.port}`,
    c.liveAt && `${short((Date.now() - c.liveAt.getTime()) / 1000)} ago`,
  ].filter(Boolean);
  return <Head id={c.id} health={c.health} share={c.percent} title={c.title} commit={c.commit} facts={facts.join(" ")} />;
}

function CanaryHead({ c, className }: { c: CanaryCopy; className: string }) {
  return <Head id="canary" className={className} health={c.health} share={c.share} title={c.title} commit={c.commit} facts={`${shortCommit(c.commit)} :${c.port}`} />;
}

interface HeadProps {
  id: CopyId | "canary";
  className?: string;
  health: Health;
  share?: number;
  title?: string;
  commit: string;
  facts: string;
}

function Head({ id, className = id, health, share, title, commit, facts }: HeadProps) {
  return (
    <div className={`version ${className} ${health === "down" ? "down" : ""}`} role="columnheader">
      <header>
        <h3>{names[id]}</h3>
        <span className={health === "down" ? "bad" : "soft"}>{healthWord[health]}</span>
        <span className="share">{share === undefined ? <span title="No visits">–</span> : `${share}%`}</span>
      </header>
      {title && <p title={title}>{title}</p>}
      <p className="mono soft" title={commit}>
        {facts}
      </p>
    </div>
  );
}

function Slot({ column, className = column, spot }: { column: CopyId | "canary"; className?: string; spot: Spot }) {
  return (
    <div className={`slot ${className} ${spot.kind === "empty" ? "nothing" : ""}`} role="cell" data-column={column}>
      {spot.kind === "plank" && (
        <span className={spot.failing ? "plank failing" : "plank"} data-on={names[column]}>
          <span>{spot.visits}</span>
          <span className="rate">{spot.rate}</span>
        </span>
      )}
      {spot.kind === "trying" && (
        <span className={spot.bad ? "trying bad" : "trying"} data-on={names[column]}>
          {spot.text}
        </span>
      )}
      {spot.kind === "left" && (
        <span className="left" title={spot.text}>
          {spot.moved && <b aria-hidden="true">←</b>}
          <span>{spot.text}</span>
        </span>
      )}
      {spot.kind === "empty" && <span className="empty" />}
    </div>
  );
}

/**
 * useCanary keeps the last canary on the page while its column closes, and opens a new one from nothing.
 * One that's there when the page loads is simply there.
 */
function useCanary(v: View, board: React.RefObject<HTMLElement | null>) {
  const here = !!v.canary;
  const now = v.canary && { canary: v.canary, cells: cellsOf(v) };
  const last = useRef(now);
  const [stage, setStage] = useState<"none" | "open" | "closing">(here ? "open" : "none");

  useLayoutEffect(() => {
    if (now) last.current = now;
  });
  useLayoutEffect(() => {
    if (here) {
      board.current?.getBoundingClientRect(); // makes the browser see the closed column first
      setStage("open");
      return;
    }
    setStage((s) => (s === "none" ? s : "closing"));
    const timer = window.setTimeout(() => setStage("none"), leaveTime);
    return () => clearTimeout(timer);
  }, [here, board]);

  const shown = now ?? (stage === "none" ? undefined : last.current);
  return { canary: shown?.canary, cells: shown?.cells ?? new Map<string, Cell>(), open: here && stage === "open" };
}

function cellsOf(v: View): Map<string, Cell> {
  const cells = new Map(v.features.flatMap((f): [string, Cell][] => (f.canary ? [[f.name, f.canary]] : [])));
  if (v.other) cells.set("other", v.other);
  return cells;
}

interface Place {
  copy: CopyId;
  failing: boolean;
  left: number;
  top: number;
}

/**
 * useSlide moves a feature's plank to its new column, and every row to its new place, so you can follow it.
 * The reason shows up where it left from, once the plank has gone.
 */
function useSlide(board: React.RefObject<HTMLElement | null>, features: FeatureView[]) {
  const last = useRef(new Map<string, Place>());

  useLayoutEffect(() => {
    const now = new Map<string, Place>();
    const rows = [...(board.current?.querySelectorAll<HTMLElement>("[data-feature]") ?? [])];
    for (const [i, row] of rows.entries()) {
      const { name, copy } = features[i]!;
      const plank = row.querySelector<HTMLElement>(".plank");
      const slot = plank?.parentElement;
      // offsetTop and offsetLeft ignore a slide that's still going.
      if (slot) now.set(name, { copy, failing: plank.classList.contains("failing"), left: slot.offsetLeft, top: (row.firstElementChild as HTMLElement).offsetTop });
    }

    const before = last.current;
    last.current = now;
    const moved = ([name, place]: [string, Place]) => before.has(name) && before.get(name)!.copy !== place.copy;
    if (![...now].some(moved) || matchMedia("(prefers-reduced-motion: reduce)").matches) return;

    const timing = { duration: slideTime, easing: "cubic-bezier(.4, 0, .2, 1)" };
    for (const [i, row] of rows.entries()) {
      const { name } = features[i]!;
      const from = before.get(name);
      const to = now.get(name);
      if (!from || !to) continue;
      const down = from.top - to.top;
      if (down) for (const cell of row.children) cell.animate([{ transform: `translateY(${down}px)` }, { transform: "none" }], timing);
      if (from.copy === to.copy) continue;
      row.querySelector(".plank")!.animate([{ transform: `translateX(${from.left - to.left}px)`, ...paint(from) }, { transform: "none", ...paint(to) }], timing);
      row.querySelector(".left")?.animate([{ opacity: 0 }, { opacity: 1 }], { duration: 250, delay: slideTime, fill: "backwards" });
    }
  });
}

/** paint is how a plank looks, the same as .plank in styles.css. */
const paint = ({ copy, failing }: Place) =>
  failing
    ? { background: "var(--bad-bg)", boxShadow: "inset 3px 0 var(--bad)" }
    : { background: `color-mix(in srgb, var(--${copy}) 13%, var(--panel))`, boxShadow: `inset 3px 0 var(--${copy})` };
