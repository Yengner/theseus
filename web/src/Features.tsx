import { useLayoutEffect, useRef, useState } from "react";
import { errorRate, inOrder, reason, type Cell, type CopyId, type FeatureView, type View } from "./state.ts";

const highErrors = 0.11; // where the router starts to step in

export function Features({ v }: { v: View }) {
  const [filter, setFilter] = useState("");
  const body = useRef<HTMLTableSectionElement>(null);
  const matches = (name: string) => name.toLowerCase().includes(filter.trim().toLowerCase());
  const shown = inOrder(v.features).filter((f) => matches(f.name));
  const other = matches("other") ? v.other : undefined;
  useSlide(body, shown);

  const onOld = v.features.filter((f) => f.copy === "old").length;
  const busiest = Math.max(1, ...v.features.map((f) => f.visits));
  const newUp = v.copies.some((c) => c.id === "new" && c.health === "up");

  return (
    <section className="panel" aria-labelledby="features">
      <h2>
        <span id="features">Features</span>{" "}
        <span className="soft">
          {v.features.length} total{onOld > 0 && `, ${onOld} on old`}
        </span>
        <input type="search" placeholder="Filter" aria-label="Filter features" value={filter} onChange={(e) => setFilter(e.target.value)} />
      </h2>
      <table>
        <thead>
          <tr>
            <th scope="col">Feature</th>
            <th scope="col">Serving</th>
            <th scope="col" className="traffic">Traffic</th>
            <th scope="col" className="num">Visits/min</th>
            <th scope="col" className="num">Errors</th>
            {v.canary && <th scope="col" className="num canary-col">Canary</th>}
            <th scope="col" className="why">Reason</th>
          </tr>
        </thead>
        <tbody ref={body}>
          {shown.map((f) => (
            <Row key={f.name} f={f} why={reason(f, v)} moved={!!f.pin && newUp} busiest={busiest} />
          ))}
          {other && <OtherRow cell={other} />}
          {shown.length === 0 && !other && (
            <tr>
              <td colSpan={v.canary ? 7 : 6} className="soft">{v.features.length ? "No match" : "No features reported"}</td>
            </tr>
          )}
        </tbody>
      </table>
    </section>
  );
}

function Row({ f, why, moved, busiest }: { f: FeatureView; why: string; moved: boolean; busiest: number }) {
  const rate = errorRate(f);
  const percent = rate > 0 && rate < 0.01 ? "<1%" : `${Math.round(rate * 100)}%`;
  return (
    <tr className={moved ? "moved" : undefined} data-feature={f.name}>
      <th scope="row">
        {f.name}
        {/* A phone has no room for the Canary and Reason columns, so they go here. */}
        {f.canary && <SmallCanary cell={f.canary} />}
        {why && <span className="why-small soft">{why}</span>}
      </th>
      <td>
        <span className={`on ${f.copy}`}>{f.copy === "new" ? "New" : "Old"}</span>
      </td>
      <td className="traffic">
        <div className="bar" aria-hidden="true">
          <i className={f.copy} style={{ width: `${(f.visits / busiest) * 100}%` }} />
        </div>
      </td>
      <td className="num">{f.visits ? f.visits.toLocaleString() : "–"}</td>
      <td className={rate >= highErrors ? "num bad" : "num"} title={`${f.errors} of ${f.visits} visits failed`}>
        {f.visits ? percent : "–"}
      </td>
      {f.canary && <CanaryCell cell={f.canary} />}
      <td className="why">{why}</td>
    </tr>
  );
}

const CanaryCell = ({ cell }: { cell: Cell }) => <td className={cell.bad ? "num canary-col bad" : "num canary-col"}>{cell.text}</td>;

const SmallCanary = ({ cell }: { cell: Cell }) => (
  <span className={cell.bad ? "canary-small bad" : "canary-small soft"}>
    Canary: {cell.text}
    {cell.text.includes(" of ") && " failed"}
  </span>
);

/** OtherRow has numbers for the canary only. The router doesn't report these visits for New and Old. */
function OtherRow({ cell }: { cell: Cell }) {
  return (
    <tr>
      <th scope="row">
        other
        <SmallCanary cell={cell} />
      </th>
      <td>–</td>
      <td className="traffic">–</td>
      <td className="num">–</td>
      <td className="num">–</td>
      <CanaryCell cell={cell} />
      <td className="why" />
    </tr>
  );
}

/** useSlide moves rows to their new places when a feature changes copy, so you can follow it. */
function useSlide(body: React.RefObject<HTMLTableSectionElement | null>, features: FeatureView[]) {
  const last = useRef(new Map<string, { copy: CopyId; top: number }>());

  useLayoutEffect(() => {
    const now = new Map<string, { copy: CopyId; top: number }>();
    const rows = [...(body.current?.querySelectorAll<HTMLElement>("tr[data-feature]") ?? [])];
    rows.forEach((row, i) => {
      const f = features[i]!;
      now.set(f.name, { copy: f.copy, top: row.offsetTop });
    });

    const switched = features.some((f) => last.current.has(f.name) && last.current.get(f.name)!.copy !== f.copy);
    if (switched && !matchMedia("(prefers-reduced-motion: reduce)").matches) {
      rows.forEach((row, i) => {
        const from = last.current.get(features[i]!.name);
        const by = from ? from.top - row.offsetTop : 0;
        if (by) row.animate([{ transform: `translateY(${by}px)` }, { transform: "none" }], { duration: 600, easing: "cubic-bezier(.4, 0, .2, 1)" });
      });
    }
    last.current = now;
  });
}
