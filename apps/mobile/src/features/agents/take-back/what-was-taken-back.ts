import { t } from '@lingui/core/macro';
import type { AgentTurn } from '@tsynapse/api';

import { nameOfTurn } from '../changes/ranges';

export type Root = { readonly name: string; readonly isGone: boolean };

export function rootOf(turn: AgentTurn, turns: readonly AgentTurn[]): Root {
  const { number, takesBack, takesBackLast = 0 } = turn;
  if (!takesBack) return { name: nameOfTurn(turn).toLowerCase(), isGone: false };
  if (takesBackLast > takesBack) {
    const all = nameOfTurn({ number: takesBack, last: takesBackLast });
    return { name: all.toLowerCase(), isGone: true };
  }
  const before = turns.find((other) => other.number === takesBack && other.number < number);
  const root = before ? rootOf(before, turns) : { name: t`turn ${takesBack}`, isGone: false };
  return { ...root, isGone: !root.isGone };
}

export function whatWasTakenBack(turn: AgentTurn, turns: readonly AgentTurn[]): string | undefined {
  if (!turn.takesBack) return undefined;
  const { name, isGone } = rootOf(turn, turns);
  return isGone ? t`${name} undone` : t`${name} brought back`;
}
