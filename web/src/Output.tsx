import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { clean, findAll, mostMatches } from "./output.ts";

interface Props {
  step: number;
  name: string;
  raw: string;
  startAtEnd: boolean; // errors come last
  live: boolean; // the run is still going
  following: boolean;
  onHold: (byScroll: boolean) => void; // stay on this step, and stop scrolling
  onBottom: () => void;
  onFollow: () => void;
}

/** Output shows one step's text. It's one text node, so thousands of lines stay fast and nothing in it can run. */
export function Output({ step, name, raw, startAtEnd, live, following, onHold, onBottom, onFollow }: Props) {
  const text = useMemo(() => clean(raw), [raw]);
  const box = useRef<HTMLPreElement>(null);
  const [query, setQuery] = useState("");
  const [current, setCurrent] = useState(-1);
  const matches = useMemo(() => findAll(text, query), [text, query]);

  // Keep the end in view while following. The last lines can arrive together with the end of the run.
  const last = useRef({ step: -1, following: false });
  useLayoutEffect(() => {
    const el = box.current!;
    const before = last.current;
    if (following || (before.following && !live)) el.scrollTop = el.scrollHeight;
    else if (before.step !== step) el.scrollTop = startAtEnd ? el.scrollHeight : 0;
    last.current = { step, following };
  }, [text, step, following, live, startAtEnd]);

  useEffect(() => setCurrent(-1), [step]);
  useHighlights(box, text, matches, current);

  function scrolled() {
    const el = box.current!;
    const atEnd = el.scrollHeight - el.scrollTop - el.clientHeight < 24;
    if (atEnd) onBottom();
    else if (following) onHold(true);
  }

  function show(index: number, list = matches) {
    if (!list.length) return setCurrent(-1);
    const i = (index + list.length) % list.length;
    setCurrent(i);
    if (following) onHold(false);
    const el = box.current!;
    const range = rangeOf(el, list[i]!);
    if (range) el.scrollTop += range.getBoundingClientRect().top - el.getBoundingClientRect().top - el.clientHeight / 2;
  }

  function search(next: string) {
    setQuery(next);
    show(0, findAll(text, next));
  }

  const total = matches.length === mostMatches ? `${mostMatches}+` : matches.length;

  return (
    <section className="panel" aria-labelledby="output">
      <h2 className="tools">
        <span id="output">
          <span className="name">{name}</span> <span className="soft">output</span>
        </span>
        {live &&
          (following ? (
            <span className="soft">Following</span>
          ) : (
            <button type="button" onClick={onFollow}>
              Follow
            </button>
          ))}
        <span className="search" role="search">
          <span className="soft num" role="status">
            {query && (matches.length ? (current >= 0 ? `${current + 1} of ${total}` : total) : "No match")}
          </span>
          <input
            type="search"
            placeholder="Search"
            aria-label="Search the output"
            value={query}
            onChange={(e) => search(e.target.value)}
            onKeyDown={(e) => {
              if (e.key !== "Enter") return;
              e.preventDefault();
              show(e.shiftKey ? Math.max(current, 0) - 1 : current + 1);
            }}
          />
          <button type="button" aria-label="Previous match" disabled={!matches.length} onClick={() => show(Math.max(current, 0) - 1)}>
            ↑
          </button>
          <button type="button" aria-label="Next match" disabled={!matches.length} onClick={() => show(current + 1)}>
            ↓
          </button>
        </span>
        <CopyButton text={text} />
      </h2>
      <pre className="output" ref={box} tabIndex={0} role="region" aria-label={`Output of ${name}`} onScroll={scrolled}>
        {text || (live && following ? "No output yet" : "No output")}
      </pre>
    </section>
  );
}

function CopyButton({ text }: { text: string }) {
  const [said, setSaid] = useState("");
  useEffect(() => {
    if (!said) return;
    const timer = setTimeout(() => setSaid(""), 2000);
    return () => clearTimeout(timer);
  }, [said]);

  async function copy() {
    try {
      await navigator.clipboard.writeText(text);
      setSaid("Copied");
    } catch {
      setSaid("Can't copy");
    }
  }
  return (
    <button type="button" className="copy-button" disabled={!text} onClick={copy}>
      <span aria-live="polite">{said || "Copy"}</span>
    </button>
  );
}

function rangeOf(box: HTMLElement, [start, end]: [number, number]): Range | undefined {
  const node = box.firstChild;
  if (!node || end > (node.nodeValue?.length ?? 0)) return undefined;
  const range = document.createRange();
  range.setStart(node, start);
  range.setEnd(node, end);
  return range;
}

/** useHighlights marks matches without touching the text. Older browsers still count and scroll. */
function useHighlights(box: React.RefObject<HTMLElement | null>, text: string, matches: [number, number][], current: number) {
  useEffect(() => {
    if (!("highlights" in CSS) || !matches.length) return;
    const ranges = matches.map((m) => rangeOf(box.current!, m)).filter((r) => r !== undefined);
    CSS.highlights.set("found", new Highlight(...ranges));
    const now = ranges[current];
    if (now) {
      const one = new Highlight(now);
      one.priority = 1;
      CSS.highlights.set("found-now", one);
    }
    return () => {
      CSS.highlights.delete("found");
      CSS.highlights.delete("found-now");
    };
  }, [box, text, matches, current]);
}
