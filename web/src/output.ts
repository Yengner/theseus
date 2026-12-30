// Working with a run's steps and their output. No React in here, so it's easy to test.

import type { Run, SwitchEvent } from "./api.ts";

/** firstStep is the step to open: the one that failed, or the one running now, or the last. */
export function firstStep(run: Run): number {
  const failed = run.steps.findIndex((s) => s.status === "failed");
  if (failed >= 0) return failed;
  const running = run.status === "running" ? run.steps.findIndex((s) => s.status === "running") : -1;
  return running >= 0 ? running : run.steps.length - 1;
}

/** clean drops terminal colors and cursor moves, which a page can't show. */
export function clean(output: string): string {
  return output
    .replace(/\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)/g, "")
    .replace(/\x1b\[[0-?]*[ -/]*[@-~]/g, "")
    .replace(/\r\n?/g, "\n");
}

export const mostMatches = 5000;

/** findAll returns where query starts and ends in text, ignoring case. */
export function findAll(text: string, query: string): [number, number][] {
  if (!query) return [];
  const pattern = new RegExp(query.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"), "gi");
  const found: [number, number][] = [];
  for (const m of text.matchAll(pattern)) {
    found.push([m.index, m.index + m[0].length]);
    if (found.length === mostMatches) break;
  }
  return found;
}

/** movedText says which features went back to old, in a few words. */
export function movedText(switched: SwitchEvent[]): string {
  const names = [...new Set(switched.map((e) => e.feature))];
  return names.length === 1 ? `${names[0]} moved to old` : `${names.length} features moved to old`;
}
