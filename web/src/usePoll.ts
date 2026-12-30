import { useEffect, useState } from "react";
import { NotFound } from "./api.ts";

export interface Poll<T> {
  data?: T;
  dataAt: number; // when data arrived
  error?: Error; // set while the hub isn't answering
}

const giveUpAfter = 5000; // ms to wait for one answer

/**
 * usePoll asks again and again, and keeps the last good answer when one fails.
 * wait picks the ms until the next question. Define it outside the component.
 */
export function usePoll<T>(ask: (app: string, signal: AbortSignal) => Promise<T>, app: string, wait: (last?: T) => number): Poll<T> {
  const [state, setState] = useState<Poll<T>>({ dataAt: 0 });

  useEffect(() => {
    let stopped = false;
    let timer = 0;
    const stop = new AbortController();

    let last: T | undefined;
    async function loop() {
      try {
        const data = await ask(app, AbortSignal.any([stop.signal, AbortSignal.timeout(giveUpAfter)]));
        last = data;
        if (!stopped) setState({ data, dataAt: Date.now() });
      } catch (err) {
        const error = err instanceof Error ? err : new Error(String(err));
        // NotFound is an answer, so the old data is wrong now. Anything else is silence.
        if (!stopped) setState((now) => (error instanceof NotFound ? { dataAt: 0, error } : { ...now, error }));
      }
      if (!stopped) timer = window.setTimeout(loop, wait(last));
    }
    loop();

    return () => {
      stopped = true;
      stop.abort();
      clearTimeout(timer);
    };
  }, [ask, app, wait]);

  return state;
}
