import { timeFormat } from 'd3-time-format';

const hour = 3_600_000;
const day = 24 * hour;

const clock = timeFormat('%H:%M');
const dayOfMonth = timeFormat('%-d %b');
const dayAndClock = timeFormat('%-d %b, %H:%M');
const dayAndYear = timeFormat('%-d %b %Y');
const month = timeFormat('%b %Y');

const isMidnight = (at: number) => clock(new Date(at)) === '00:00';

export function whenOf(at: number, times: readonly number[]): string {
  const span = (times.at(-1) ?? 0) - (times[0] ?? 0);
  if (times.every(isMidnight)) return (span < 300 * day ? dayOfMonth : dayAndYear)(new Date(at));
  return (span < day ? clock : dayAndClock)(new Date(at));
}

export function tickText(tick: Date, step: number): string {
  if (step >= 27 * day) return month(tick);
  return step >= day || isMidnight(tick.getTime()) ? dayOfMonth(tick) : clock(tick);
}
