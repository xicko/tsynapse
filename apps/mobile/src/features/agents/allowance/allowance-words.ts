import { plural, t } from '@lingui/core/macro';
import type { AgentAllowance, AgentSession } from '@tsynapse/api';

import { inThousands } from '../steering/room';

export type AllowanceChoice = { readonly tokens: number; readonly minutes: number };

export const noAllowance: AllowanceChoice = { tokens: 0, minutes: 0 };

const tokenSteps = [500_000, 1_000_000, 2_000_000, 5_000_000, 10_000_000];
const minuteSteps = [30, 60, 120, 240, 480];
const minutesInHour = 60;

function tokensInWords(tokens: number): string {
  const used = inThousands(tokens);
  return t`${used} tokens`;
}

const part = (used: string, allowed: string): string => t`${used} of ${allowed}`;

export function timeInWords(minutes: number): string {
  if (minutes < minutesInHour || minutes % minutesInHour > 0) {
    return plural(minutes, { one: '# minute', other: '# minutes' });
  }
  return plural(minutes / minutesInHour, { one: '# hour', other: '# hours' });
}

function withOwn(steps: readonly number[], own: number): readonly number[] {
  return own === 0 || steps.includes(own) ? steps : [...steps, own].sort((a, b) => a - b);
}

const choices = (steps: readonly number[], nameOf: (step: number) => string) => [
  { value: 0, label: t`No limit` },
  ...steps.map((value) => ({ value, label: nameOf(value) })),
];

export const tokenChoices = (own: number) => choices(withOwn(tokenSteps, own), inThousands);

export const minuteChoices = (own: number) => choices(withOwn(minuteSteps, own), timeInWords);

export function allowanceOf({ allowance }: Pick<AgentSession, 'allowance'>): AllowanceChoice {
  return { tokens: allowance?.tokens ?? 0, minutes: allowance?.minutes ?? 0 };
}

export function isSameAllowance(left: AllowanceChoice, right: AllowanceChoice): boolean {
  return left.tokens === right.tokens && left.minutes === right.minutes;
}

export function asBody({ tokens, minutes }: AllowanceChoice): AgentAllowance | undefined {
  if (tokens === 0 && minutes === 0) return undefined;
  return { ...(tokens > 0 ? { tokens } : {}), ...(minutes > 0 ? { minutes } : {}) };
}

export function allowanceInShort({ tokens, minutes }: AllowanceChoice): string {
  const parts = [tokens > 0 && tokensInWords(tokens), minutes > 0 && timeInWords(minutes)];
  return parts.filter(Boolean).join(' · ') || t`No limit`;
}

export function allowanceUsed({ allowance }: Pick<AgentSession, 'allowance'>): string | undefined {
  if (!allowance) return undefined;
  const { tokens, minutes, usedTokens, workedMinutes } = allowance;
  return [
    tokens && part(inThousands(usedTokens), tokensInWords(tokens)),
    minutes && part(timeInWords(workedMinutes), timeInWords(minutes)),
  ]
    .filter(Boolean)
    .join(' · ');
}
