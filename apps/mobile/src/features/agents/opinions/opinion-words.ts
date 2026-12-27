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
  return state === 'working' ? `${name} looks at it` : `Second opinion of ${name}`;
}

export function opinionInShort({ state, text = '', failure = '' }: AgentOpinion): string {
  switch (state) {
    case 'working':
      return '';
    case 'done':
      return withoutMarks(text);
    case 'stopped':
      return 'Stopped before it answered.';
    case 'failed':
      return sentence(revealHidden(failure) || 'It gave no answer');
  }
}

export function judgeName({ provider, same }: AgentOpinionChoice): string {
  return same ? `${providerName(provider)}, in a new session` : providerName(provider);
}

export function roomOfJudge(
  { left, resetsAt, obstacle }: AgentOpinionChoice,
  now: number,
): string | undefined {
  if (obstacle) {
    const again = resetsAt ? ` Starts again ${comingTime(resetsAt, now)}.` : '';
    return `${sentence(revealHidden(obstacle))}${again}`;
  }
  return left === undefined ? undefined : `${Math.round(left)}% left`;
}

export function whyNobody(choices: readonly AgentOpinionChoice[], now: number): string {
  if (choices.length === 0) return 'No agent program is on this computer.';
  return choices
    .map((choice) => `${providerName(choice.provider)}: ${roomOfJudge(choice, now)}`)
    .join('\n');
}

export function whatItTakes({ usual }: AgentOpinionChoice, textTokens: number): string {
  return usual
    ? `Takes about ${tokensShown(usual)}, as the last ones did.`
    : `Reads about ${inThousands(textTokens)} tokens, and the files it looks into.`;
}

export function whoReads({ provider }: AgentOpinionChoice, isPlan: boolean): string {
  const read = isPlan ? 'The task and the plan' : 'The task, the answer and the changes';
  return `${read} go to ${companyName(provider)}. It only reads.`;
}
