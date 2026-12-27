import type { AgentEvent } from '@tsynapse/api';

import { firstEventOf, isStep, statusOf, type Entry, type Step } from '../sessions/steps/step';
import type { StepsRow, TimelineRow } from '../sessions/timeline-rows';

import type { ShownWork } from './shown-work';

const eventsOf = (entry: Entry): readonly AgentEvent[] =>
  isStep(entry)
    ? [entry.started, ...entry.notes, entry.ended].filter((event) => event !== undefined)
    : [entry.note];

const waits = (entry: Entry) => isStep(entry) && statusOf(entry) === 'waiting';

const isNote = ({ kind, tool, asked }: AgentEvent) => kind === 'state' && Boolean(tool) && !asked;

function onlyWhatWaits(row: StepsRow): readonly StepsRow[] {
  const entries = row.entries.filter(waits);
  return entries.length > 0 ? [{ ...row, entries, events: entries.flatMap(eventsOf) }] : [];
}

function eachOnItsOwn(row: StepsRow): readonly StepsRow[] {
  return row.entries.map((entry, index) => ({
    ...row,
    key: index === 0 ? row.key : (firstEventOf(entry)?.sequence ?? 0).toString(),
    entries: [entry],
    events: eventsOf(entry),
    isLast: row.isLast && index === row.entries.length - 1,
  }));
}

function inAnswers(row: TimelineRow): readonly TimelineRow[] {
  if (row.kind === 'steps') return onlyWhatWaits(row);
  return row.kind === 'helper' || (row.kind === 'event' && isNote(row.events[0])) ? [] : [row];
}

export function shownRows(rows: readonly TimelineRow[], shown: ShownWork): readonly TimelineRow[] {
  if (shown === 'steps') return rows;
  if (shown === 'everything') {
    return rows.flatMap<TimelineRow>((row) => (row.kind === 'steps' ? eachOnItsOwn(row) : [row]));
  }
  const said = rows.flatMap(inAnswers);
  return said.at(-1)?.kind === 'news' ? said.slice(0, -1) : said;
}

export function newestRunning(rows: readonly TimelineRow[]): Step | undefined {
  const last = rows.at(-1);
  if (last?.kind !== 'steps') return undefined;
  return last.entries.filter(isStep).findLast((step) => statusOf(step) === 'running');
}

export type Seen = { readonly key: string; readonly offset: number };

const firstOf = ({ events }: TimelineRow) => events[0]?.sequence;

function standsFor(row: TimelineRow, after: readonly TimelineRow[]): TimelineRow | undefined {
  const sequence = firstOf(row);
  return (
    after.find(({ key }) => key === row.key) ??
    after.find(({ events }) => events.some((event) => event.sequence === sequence))
  );
}

export function placeAfter(
  seen: readonly Seen[],
  before: readonly TimelineRow[],
  after: readonly TimelineRow[],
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
