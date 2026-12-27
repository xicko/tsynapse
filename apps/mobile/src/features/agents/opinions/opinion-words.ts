import { t } from '@lingui/core/macro';
import type { AgentOpinion, AgentOpinionChoice } from '@tsynapse/api';

import { sentence } from '@/features/nodes/capabilities';
import { comingTime } from '@/time/format-time';

import { companyName, providerName } from '../names';
import { withoutMarks } from '../projects/project-words';
import { inThousands } from '../steering/room';
import { revealHidden } from '../text/plain-text';
import { tokensShown } from '../tokens/token-words';

export function opinionTitle({ provider, state }: AgentOpinion): string {
  const name = providerName(provider);
  return state === 'working' ? t`${name} looks at it` : t`Second opinion of ${name}`;
}

export function opinionInShort({ state, text = '', failure = '' }: AgentOpinion): string {
  switch (state) {
    case 'working':
      return '';
    case 'done':
      return withoutMarks(text);
    case 'stopped':
      return t`Stopped before it answered.`;
    case 'failed':
      return sentence(revealHidden(failure) || t`It gave no answer`);
  }
}

export function judgeName({ provider, same }: AgentOpinionChoice): string {
  return same ? t`${providerName(provider)}, in a new session` : providerName(provider);
}

export function roomOfJudge(
  { left, resetsAt, obstacle }: AgentOpinionChoice,
  now: number,
): string | undefined {
  if (obstacle) {
    const why = sentence(revealHidden(obstacle));
    if (!resetsAt) return why;
    const when = comingTime(resetsAt, now);
    return `${why} ${t`Starts again ${when}.`}`;
  }
  if (left === undefined) return undefined;
  const percent = Math.round(left);
  return t`${percent}% left`;
}

export function whyNobody(choices: readonly AgentOpinionChoice[], now: number): string {
  if (choices.length === 0) return t`No agent program is on this computer.`;
  return choices
    .map((choice) => `${providerName(choice.provider)}: ${roomOfJudge(choice, now)}`)
    .join('\n');
}

export function whatItTakes({ usual }: AgentOpinionChoice, textTokens: number): string {
  return usual
    ? t`Takes about ${tokensShown(usual)}, as the last ones did.`
    : t`Reads about ${inThousands(textTokens)} tokens, and the files it looks into.`;
}

export function whoReads({ provider }: AgentOpinionChoice, isPlan: boolean): string {
  const company = companyName(provider);
  return isPlan
    ? t`The task and the plan go to ${company}. It only reads.`
    : t`The task, the answer and the changes go to ${company}. It only reads.`;
}
