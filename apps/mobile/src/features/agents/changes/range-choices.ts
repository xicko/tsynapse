import { t } from '@lingui/core/macro';
import type { AgentTurn } from '@tsynapse/api';
import type { MenuItem } from '@tsynapse/ui';

import { revealHidden } from '@/components/plain-text';

import { whatWasTakenBack } from '../take-back/what-was-taken-back';

import { detailOfTurn } from './range-text';
import { everything, keyOf, nameOfTurn, type Range } from './ranges';

export const rangesTitle = t`Which changes to show`;

type Offered = { readonly range: Range; readonly label: string; readonly detail: string };

type RangeChoices = {
  readonly turns: readonly AgentTurn[];
  readonly range: Range;
  readonly lastLook: number | undefined;
  readonly now: number;
  readonly onChoose: (range: Range) => void;
};

function titleOf(turn: AgentTurn, turns: readonly AgentTurn[]): string {
  const prompt = whatWasTakenBack(turn, turns) ?? revealHidden(turn.prompt);
  return prompt ? `${nameOfTurn(turn)}: ${prompt}` : nameOfTurn(turn);
}

export function rangeChoices(choices: RangeChoices): readonly MenuItem[] {
  const { turns, range, lastLook, now, onChoose } = choices;
  const offered: readonly Offered[] = [
    { range: everything, label: t`Everything`, detail: t`Since the session began` },
    ...(lastLook === undefined
      ? []
      : [
          {
            range: { name: 'after' as const, turn: lastLook },
            label: t`Since you last looked`,
            detail: t`Everything after turn ${lastLook}`,
          },
        ]),
    ...[...turns].reverse().map((turn) => ({
      range: { name: 'turn' as const, turn: turn.number },
      label: titleOf(turn, turns),
      detail: detailOfTurn(turn, now),
    })),
  ];
  return offered.map((offer) => ({
    name: keyOf(offer.range),
    label: offer.label,
    detail: offer.detail,
    chosen: keyOf(offer.range) === keyOf(range),
    run: () => onChoose(offer.range),
  }));
}
