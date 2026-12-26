import { scaleLinear, scaleTime } from 'd3-scale';
import { line } from 'd3-shape';

import { momentsOf, withGaps, type Line, type Point } from './points';
import { tickText } from './words-of-time';

export type Range = {
  readonly from?: number | undefined;
  readonly until?: number | undefined;
  readonly low?: number | undefined;
  readonly high?: number | undefined;
  readonly longestStep?: number | undefined;
};

type Size = { readonly width: number; readonly height: number; readonly edge: number };

function scalesOf(lines: readonly Line[], range: Range, { width, height, edge }: Size) {
  const moments = momentsOf(lines);
  const values = moments.flatMap((moment) => moment.values.filter((value) => value !== undefined));
  const low = range.low ?? values.reduce((least, value) => Math.min(least, value), 0);
  const most = values.reduce((highest, value) => Math.max(highest, value), range.high ?? low);
  const { from = moments[0]?.at ?? 0, until = moments.at(-1)?.at ?? 0 } = range;
  return {
    moments,
    across: scaleTime()
      .domain([from, until])
      .range([edge, width - edge]),
    down: scaleLinear()
      .domain([low, most > low ? most : low + 1])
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

export function thinPath(points: readonly Point[], range: Range, size: Size): string {
  return pathOf(withGaps(points, range.longestStep), scalesOf([{ name: '', points }], range, size));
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
  const times = timesOf(across, size.width);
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
