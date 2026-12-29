import { t } from '@lingui/core/macro';
import type { AgentTurn } from '@tsynapse/api';

import type { Side } from '../sessions/steps/numbered-lines';

export type Range =
  | { readonly name: 'everything' }
  | { readonly name: 'turn'; readonly turn: number }
  | { readonly name: 'after'; readonly turn: number };

export const everything: Range = { name: 'everything' };

export function keyOf(range: Range): string {
  return range.name === 'everything' ? range.name : `${range.name}-${range.turn}`;
}

export function queryOf(range: Range): { readonly turn?: number; readonly after?: number } {
  return range.name === 'everything' ? {} : { [range.name]: range.turn };
}

export function turnIn(range: Range, turns: readonly AgentTurn[]): AgentTurn | undefined {
  return range.name === 'turn' ? turns.find(({ number }) => number === range.turn) : undefined;
}

export function viewOf(range: Range, side: Side, isOver: boolean): string | undefined {
  if (range.name === 'everything') return undefined;
  return side === 'new' && !(range.name === 'turn' && isOver) ? undefined : keyOf(range);
}

export function turnOfView(view: string | undefined): string | undefined {
  return /^turn-(\d+)$/.exec(view ?? '')?.[1];
}

export function nameOfTurn({ number, last }: Pick<AgentTurn, 'number' | 'last'>): string {
  return last > number ? t`Turns ${number} to ${last}` : t`Turn ${number}`;
}
