import type { Copy, Health, View } from "./state.ts";
import { shortCommit } from "./state.ts";
import { short } from "./time.ts";

const healthWord: Record<Health, string> = { up: "Healthy", down: "Down", unknown: "Unknown" };

const rowHeight = 58; // these two match .copy and #copies in styles.css
const rowGap = 8;
const widest = 22; // px, when every visit goes to one copy

/** Copies shows the router and one row for each running copy. */
export function Copies({ v }: { v: View }) {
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
        <Wires copies={v.copies} total={v.visits} />
        <ul className="copies">
          {v.copies.map((c) => (
            <CopyRow key={c.id} c={c} total={v.visits} />
          ))}
        </ul>
      </div>
    </section>
  );
}

function CopyRow({ c, total }: { c: Copy; total: number }) {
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
        <div className="share">{total ? `${Math.round((c.visits / total) * 100)}%` : "–"}</div>
        <span className="soft">{c.visits.toLocaleString()}/min</span>
      </div>
    </li>
  );
}

/** Wires draws one line per copy. Its thickness is that copy's part of the visits. */
function Wires({ copies, total }: { copies: Copy[]; total: number }) {
  const height = copies.length * (rowHeight + rowGap) - rowGap;
  let y = (height - (total ? widest : 0)) / 2;
  return (
    <svg className="wires" viewBox={`0 0 110 ${height}`} preserveAspectRatio="none" style={{ height }} aria-hidden="true">
      {copies.map((c, i) => {
        const width = total ? (c.visits / total) * widest : 0;
        const from = y + width / 2;
        const to = i * (rowHeight + rowGap) + rowHeight / 2;
        y += width;
        const d = `M0 ${from} C55 ${from} 55 ${to} 110 ${to}`;
        return (
          <path key={c.id} className={width ? c.id : "idle"} style={{ d: `path("${d}")`, strokeWidth: width ? Math.max(2, width) : 1.5 } as React.CSSProperties} d={d} />
        );
      })}
    </svg>
  );
}
