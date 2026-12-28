import type { AgentEvent } from '@tsynapse/api';

import { isAskedTool } from '../approvals/asked-kind';
import type { LiveState, ShownBlock } from '../live/live-blocks';
import { waitingMessages, type StoredPlaces } from '../live/stored-places';
import { answerParts, type AnswerPart } from '../text/answer-parts';

import type { Entry } from './steps/step';

export type StepsRow = {
  readonly kind: 'steps';
  readonly key: string;
  readonly events: readonly AgentEvent[];
  readonly entries: readonly Entry[];
  readonly isLast: boolean;
};

export type HelperStart = AgentEvent & { readonly helperId: string };

type LiveRow = {
  readonly kind: 'live';
  readonly key: string;
  readonly id: string;
  readonly events: readonly AgentEvent[];
  readonly event?: AgentEvent;
  readonly block?: ShownBlock;
};

export type StoredRow =
  | { readonly kind: 'news'; readonly key: 'news'; readonly events: readonly [] }
  | {
      readonly kind: 'event';
      readonly key: string;
      readonly events: readonly [AgentEvent];
      readonly isUnread?: boolean;
    }
  | {
      readonly kind: 'answer';
      readonly key: string;
      readonly events: readonly AgentEvent[];
      readonly part: AnswerPart;
    }
  | {
      readonly kind: 'helper';
      readonly key: string;
      readonly events: readonly [HelperStart];
      readonly isBelowAnother: boolean;
    }
  | StepsRow;

export type TimelineRow = StoredRow | LiveRow;

type Written = { readonly state: LiveState; readonly places: StoredPlaces };

type OpenStep = {
  started: AgentEvent | undefined;
  ended: AgentEvent | undefined;
  readonly notes: AgentEvent[];
  readonly events: AgentEvent[];
  isOver: boolean;
};

type OpenEntry = OpenStep | { readonly note: AgentEvent };

type OpenRow = Omit<StepsRow, 'entries' | 'events' | 'isLast'> & {
  readonly events: AgentEvent[];
  readonly entries: OpenEntry[];
};

type StepInRow = { readonly step: OpenStep; readonly row: OpenRow };

type BuiltRow = Exclude<TimelineRow, StepsRow> | OpenRow;

export type TimelineOptions = {
  readonly newsAfter?: number | undefined;
  readonly pageStarts?: readonly number[];
  readonly live?: Written;
};

const news = { kind: 'news', key: 'news', events: [] } as const;
const busyStates = ['waiting', 'working'];
const toolWithoutResult = 'web search';

function isOfHelper(event: AgentEvent): event is HelperStart {
  return Boolean(event.helperId);
}

function isNote({ kind, tool, asked, text = '' }: AgentEvent): boolean {
  return kind === 'state' && !asked && Boolean(tool) && busyStates.includes(text);
}

function announcesAsking({ kind, tool, text }: AgentEvent): boolean {
  return kind === 'state' && text === 'waiting' && isAskedTool(tool);
}

export function endsTurn({ kind, tool, text = '' }: AgentEvent): boolean {
  return kind === 'state' && !tool && text !== 'starting' && !busyStates.includes(text);
}

function bySequence(first: AgentEvent, second: AgentEvent): number {
  return first.sequence - second.sequence;
}

export function isBehindTheWork(row: { readonly kind: string; readonly isUnread?: boolean }) {
  return row.kind === 'news' || Boolean(row.isUnread);
}

function liveRow(id: string) {
  return { kind: 'live', key: `live:${id}`, id, events: [] } as const;
}

class RowBuilder {
  private readonly rows: BuiltRow[] = [];
  private readonly starts: number[];
  private group: OpenRow | undefined;
  private running: StepInRow[] = [];
  private cutOff: StepInRow[] = [];
  private readonly answers = new Map<string, number>();
  private readonly helpers = new Set<string>();
  private readonly unread = new Set<string>();
  private pageStart: number | undefined;
  private newsAfter: number | undefined;
  private readonly live: Written | undefined;

  constructor({ newsAfter, pageStarts = [], live }: TimelineOptions) {
    this.newsAfter = newsAfter;
    this.live = live;
    this.starts = [...pageStarts].sort((first, second) => second - first);
  }

  add(event: AgentEvent) {
    if (announcesAsking(event)) return;
    this.passBorders(event.sequence);
    if (isOfHelper(event)) this.addHelper(event);
    else if (event.kind === 'tool') this.addStep(event);
    else if (event.kind === 'result') this.end(event);
    else if (!isNote(event) || !this.note(event)) this.addOther(event);
    if (this.running.length === 0) this.unread.clear();
  }

  finish(): readonly TimelineRow[] {
    for (const block of this.live ? waitingMessages(this.live) : []) {
      this.rows.push({ ...liveRow(block.id), block });
    }
    const rows = this.rows.map((row) =>
      row.kind === 'event' && this.unread.has(row.key) ? { ...row, isUnread: true } : row,
    );
    const last = rows.findLastIndex((row) => !isBehindTheWork(row));
    return rows.map((row, index) =>
      row.kind === 'steps'
        ? { ...row, events: row.events.sort(bySequence), isLast: index === last }
        : row,
    );
  }

  private passBorders(sequence: number) {
    if (this.newsAfter !== undefined && sequence > this.newsAfter) {
      if (this.rows.length > 0) this.rows.push(news);
      this.newsAfter = undefined;
      this.group = undefined;
    }
    for (let next = this.starts.at(-1); next !== undefined && next <= sequence;) {
      this.pageStart = next;
      this.group = undefined;
      this.starts.pop();
      next = this.starts.at(-1);
    }
  }

  private keyFor(event: AgentEvent): string {
    const key = this.pageStart ?? event.sequence;
    this.pageStart = undefined;
    return key.toString();
  }

  private groupFor(event: AgentEvent): OpenRow {
    if (!this.group) {
      this.group = { kind: 'steps', key: this.keyFor(event), events: [], entries: [] };
      this.rows.push(this.group);
    }
    return this.group;
  }

  private addHelper(event: HelperStart) {
    if (this.helpers.has(event.helperId)) return;
    this.helpers.add(event.helperId);
    this.group = undefined;
    const isBelowAnother = this.rows.at(-1)?.kind === 'helper';
    this.rows.push({ kind: 'helper', key: this.keyFor(event), events: [event], isBelowAnother });
  }

  private addStep(event: AgentEvent) {
    const row = this.groupFor(event);
    const isStart = event.kind === 'tool';
    const endsUnseen = isStart && !event.call && event.tool === toolWithoutResult;
    const step: OpenStep = {
      started: isStart ? event : undefined,
      ended: isStart ? undefined : event,
      notes: [],
      events: [event],
      isOver: endsUnseen,
    };
    row.entries.push(step);
    row.events.push(event);
    if (isStart && !endsUnseen) this.running.push({ step, row });
  }

  private end(event: AgentEvent) {
    const found = event.call ? this.startOf(event.call) : this.onlyRunning(event.tool);
    if (!found) {
      this.addStep(event);
      if (!event.call) this.countAnswer(event.tool);
      return;
    }
    found.step.ended = event;
    found.row.events.push(event);
    this.running = this.running.filter((open) => open !== found);
    this.cutOff = this.cutOff.filter((open) => open !== found);
  }

  private startOf(call: string) {
    return [...this.cutOff, ...this.running].findLast(({ step }) => step.started?.call === call);
  }

  private withoutCall(tool: string | undefined) {
    return this.running.filter(({ step }) => !step.started?.call && step.started?.tool === tool);
  }

  private onlyRunning(tool: string | undefined) {
    const open = this.withoutCall(tool);
    return open.length === 1 ? open[0] : undefined;
  }

  private countAnswer(tool = '') {
    const open = this.withoutCall(tool);
    const count = (this.answers.get(tool) ?? 0) + 1;
    this.answers.set(tool, count);
    if (count < open.length) return;
    this.answers.delete(tool);
    for (const { step } of open) step.isOver = true;
    this.running = this.running.filter((entry) => !open.includes(entry));
  }

  private note(event: AgentEvent): boolean {
    const open = this.running.filter(({ step }) => step.started?.tool === event.tool);
    const [found] = open;
    if (found && open.length === 1) {
      found.step.notes.push(event);
      found.row.events.push(event);
      return true;
    }
    if (!this.group) return false;
    this.group.entries.push({ note: event });
    this.group.events.push(event);
    return true;
  }

  private addOther(event: AgentEvent) {
    this.group = undefined;
    const key = this.keyFor(event);
    if (event.kind !== 'message') {
      this.rows.push({ kind: 'event', key, events: [event] });
      if (event.kind === 'prompt') {
        this.unread.add(key);
        this.cutOff = [];
      }
      if (endsTurn(event)) this.endTurn();
      return;
    }
    this.unread.clear();
    const id = this.live?.places.get(event.sequence);
    if (id !== undefined) {
      this.rows.push({ ...liveRow(id), events: [event], event });
      return;
    }
    for (const [index, part] of answerParts(event).entries()) {
      this.rows.push({
        kind: 'answer',
        key: index === 0 ? key : `${event.sequence.toString()}.${index.toString()}`,
        events: index === 0 ? [event] : [],
        part,
      });
    }
  }

  private endTurn() {
    for (const { step } of this.running) step.isOver = true;
    if (this.running.length > 0) this.cutOff = this.running;
    this.running = [];
    this.answers.clear();
  }
}

export function timelineRows(
  events: readonly AgentEvent[],
  options: TimelineOptions = {},
): readonly TimelineRow[] {
  const builder = new RowBuilder(options);
  for (const event of events) builder.add(event);
  return builder.finish();
}
