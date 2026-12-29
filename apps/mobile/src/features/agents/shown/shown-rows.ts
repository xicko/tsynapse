import type { AgentEvent } from '@tsynapse/api';

import { firstEventOf, isStep, statusOf, type Entry, type Step } from '../sessions/steps/step';
import {
  endsTurn,
  isBehindTheWork,
  type StepsRow,
  type TimelineRow,
} from '../sessions/timeline-rows';

import type { ShownWork } from './shown-work';

const eventsOf = (entry: Entry): readonly AgentEvent[] =>
  isStep(entry)
    ? [entry.started, ...entry.notes, entry.ended].filter((event) => event !== undefined)
    : [entry.note];

const isNote = ({ kind, tool, asked }: AgentEvent) => kind === 'state' && Boolean(tool) && !asked;

const goesOn = (event: AgentEvent) =>
  endsTurn(event) || (event.kind === 'state' && Boolean(event.tool) && event.text === 'working');

const lastGoingOn = (rows: readonly TimelineRow[]) =>
  rows.flatMap(({ events }) => events.filter(goesOn)).at(-1)?.sequence ?? 0;

function eachOnItsOwn(row: StepsRow): readonly StepsRow[] {
  return row.entries.map((entry, index) => ({
    ...row,
    key: index === 0 ? row.key : (firstEventOf(entry)?.sequence ?? 0).toString(),
    entries: [entry],
    events: eventsOf(entry),
    isLast: row.isLast && index === row.entries.length - 1,
  }));
}

function answersOf(
  rows: readonly TimelineRow[],
  sought: number | undefined,
): readonly TimelineRow[] {
  const wentOnAt = lastGoingOn(rows);
  const isSought = ({ events }: TimelineRow) => events.some(({ sequence }) => sequence === sought);
  const waits = (event: AgentEvent | undefined) =>
    event !== undefined && event.text === 'waiting' && event.sequence > wentOnAt;
  const waitsIn = (entry: Entry) =>
    isStep(entry) ? statusOf(entry) === 'waiting' && waits(entry.notes.at(-1)) : waits(entry.note);
  return rows.flatMap<TimelineRow>((row) => {
    if (row.kind === 'steps') {
      return eachOnItsOwn(row).filter((own) => isSought(own) || own.entries.some(waitsIn));
    }
    const isWork = row.kind === 'helper' || (row.kind === 'event' && isNote(row.events[0]));
    return isWork && !isSought(row) && !waits(row.events[0]) ? [] : [row];
  });
}

export function shownRows(
  rows: readonly TimelineRow[],
  shown: ShownWork,
  sought?: number,
): readonly TimelineRow[] {
  if (shown === 'steps') return rows;
  if (shown === 'everything') {
    return rows.flatMap<TimelineRow>((row) => (row.kind === 'steps' ? eachOnItsOwn(row) : [row]));
  }
  const said = answersOf(rows, sought);
  return said.at(-1)?.kind === 'news' ? said.slice(0, -1) : said;
}

export function newestRunning(rows: readonly TimelineRow[]): Step | undefined {
  const last = rows.findLast((row) => !isBehindTheWork(row));
  if (last?.kind !== 'steps') return undefined;
  return last.entries.filter(isStep).findLast((step) => statusOf(step) === 'running');
}

export type PlacedRow = Pick<TimelineRow, 'key' | 'events'>;
export type Seen = { readonly key: string; readonly offset: number };

const firstOf = ({ events }: PlacedRow) => events[0]?.sequence;

function standsFor(row: PlacedRow, after: readonly PlacedRow[]): PlacedRow | undefined {
  const sequence = firstOf(row);
  return (
    after.find(({ key }) => key === row.key) ??
    after.find(({ events }) => events.some((event) => event.sequence === sequence))
  );
}

export function placeAfter(
  seen: readonly Seen[],
  before: readonly PlacedRow[],
  after: readonly PlacedRow[],
): Seen | undefined {
  const inView = [...seen].sort((one, other) => Number(one.offset < 0) - Number(other.offset < 0));
  for (const { key, offset } of inView) {
    const row = before.find((known) => known.key === key);
    const same = row && standsFor(row, after);
    if (same) return { key: same.key, offset };
  }
  const last = before.find(({ key }) => key === seen.at(-1)?.key);
  const from = last && firstOf(last);
  const next = from === undefined ? undefined : after.find((row) => (firstOf(row) ?? 0) > from);
  return next && { key: next.key, offset: Math.max(0, seen[0]?.offset ?? 0) };
}
