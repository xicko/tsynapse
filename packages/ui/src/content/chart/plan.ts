import { scaleLinear, scaleTime } from 'd3-scale';
import { line } from 'd3-shape';

import { momentsOf, withGaps, type Line, type Point } from './points';
import { endsOf, type Range, type Size } from './range';
import { tickText } from './words-of-time';

function scalesOf(lines: readonly Line[], range: Range, { width, height, edge }: Size) {
  const moments = momentsOf(lines);
  const { from, until, low, high } = endsOf(moments, range);
  return {
    moments,
    across: scaleTime()
      .domain([from, until])
      .range([edge, width - edge]),
    down: scaleLinear()
      .domain([low, high])
      .range([height - edge, edge])
      .clamp(true),
  };
}

type Scales = Pick<ReturnType<typeof scalesOf>, 'across' | 'down'>;

function pathOf(points: readonly Point[], { across, down }: Scales): string {
  return (
    line<Point>()
      .defined(({ value }) => value !== undefined && Number.isFinite(value))
      .x(({ at }) => across(at))
      .y(({ value }) => down(value ?? 0))
      .digits(1)(points) ?? ''
  );
}

const day = 24 * 3_600_000;
const longestOfDays = 20;

function atEqualDays(times: readonly Date[]): readonly Date[] {
  const steps = times.slice(1).map((time, index) => Number(time) - Number(times[index]));
  const days = Math.round(Math.max(...steps) / day);
  const last = times.at(-1);
  if (!last || days < 2 || days > longestOfDays) return times;
  return times
    .map((_, index) => new Date(last.getFullYear(), last.getMonth(), last.getDate() - index * days))
    .filter((time) => time >= (times[0] ?? time))
    .reverse();
}

const usualRoomOfTime = 96;
const leastRoomOfTime = 56;
const linesAcross = 3;

function timesOf(across: Scales['across'], width: number): readonly Date[] {
  const usual = Math.max(2, Math.floor(width / usualRoomOfTime));
  const most = Math.max(2, Math.floor(width / leastRoomOfTime));
  const coarse = across.ticks(usual);
  if (coarse.length > 1) return coarse;
  const finer = across.ticks(most);
  return finer.length <= most ? finer : coarse;
}

export function planOf(lines: readonly Line[], range: Range, size: Size) {
  const { moments, across, down } = scalesOf(lines, range, size);
  down.nice(linesAcross);
  const times = atEqualDays(timesOf(across, size.width));
  const step = Number(times[1] ?? 0) - Number(times[0] ?? 0);
  return {
    moments,
    places: moments.map(({ at }) => across(at)),
    heightOf: (value: number) => down(value),
    paths: lines.map(({ points }) => pathOf(withGaps(points, range.longestStep), { across, down })),
    levels: down.ticks(linesAcross).map((value) => ({ value, y: down(value) })),
    times: times.map((time) => ({ text: tickText(time, step), x: across(time) })),
  };
}

export type Plan = ReturnType<typeof planOf>;
