/** hubTime reads the hub's two formats: "2026-12-30 00:26:53" in UTC, and RFC 3339. */
export function hubTime(at: string): Date {
  return new Date(at.includes("T") ? at : at.replace(" ", "T") + "Z");
}

export const isUnset = (at: string) => !at || at.startsWith("0001");

/** short says a number of seconds in its biggest unit, like 2s or 14h. */
export function short(seconds: number): string {
  const s = Math.max(0, Math.floor(seconds));
  if (s < 60) return `${s}s`;
  if (s < 3600) return `${Math.floor(s / 60)}m`;
  if (s < 86400) return `${Math.floor(s / 3600)}h`;
  return `${Math.floor(s / 86400)}d`;
}

/** clock is the time for today, and the day for anything older. */
export function clock(at: Date, now = new Date()): string {
  return at.toDateString() === now.toDateString()
    ? at.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", hourCycle: "h23" })
    : at.toLocaleDateString([], { month: "short", day: "numeric" });
}

/** stamp is like clock, but keeps the time on older days. */
export function stamp(at: Date, now = new Date()): string {
  const time = at.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", hourCycle: "h23" });
  return at.toDateString() === now.toDateString() ? time : `${at.toLocaleDateString([], { month: "short", day: "numeric" })} ${time}`;
}

/** duration is how long something took, like 12s or 2m 5s. */
export function duration(seconds: number): string {
  return seconds < 60 ? `${seconds}s` : `${Math.floor(seconds / 60)}m ${seconds % 60}s`;
}
