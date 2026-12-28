import type { AgentEvent } from '@tsynapse/api';

import { timeTaken } from '@/time/format-time';

import { endsTurn } from '../sessions/timeline-rows';

type Turn = { readonly beganAt: string | undefined; readonly isWhole: boolean };

function beginsTurn({ kind, tool, text }: AgentEvent): boolean {
  return kind === 'prompt' || (kind === 'state' && !tool && text === 'working');
}

function turnUntil(events: readonly AgentEvent[], end: number): Turn {
  const before = events.slice(0, end).findLastIndex(endsTurn);
  const began = events.slice(before + 1, end).find(beginsTurn);
  return { beganAt: began?.at, isWhole: before !== -1 || events.at(0)?.sequence === 1 };
}

export function currentTurn(events: readonly AgentEvent[]): Turn {
  return turnUntil(events, events.length);
}

function lastEnd(events: readonly AgentEvent[]): number {
  const last = events.findLastIndex(endsTurn);
  const told = events.slice(0, last + 1);
  const work = told.findLastIndex((event) => event.kind !== 'state' || beginsTurn(event));
  const isEnd = (event: AgentEvent) => endsTurn(event) && event.text === told[last]?.text;
  return told.findIndex((event, index) => index > work && isEnd(event));
}

export function lastTurnTook(
  events: readonly AgentEvent[],
  knownBeginning: string | undefined,
): string | undefined {
  const end = lastEnd(events);
  const ended = events[end];
  if (!ended) return undefined;
  const { beganAt, isWhole } = turnUntil(events, end);
  const from = isWhole ? beganAt : knownBeginning;
  return from === undefined ? undefined : timeTaken(from, Date.parse(ended.at));
}
