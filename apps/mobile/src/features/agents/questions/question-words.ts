import type {
  AgentProvider,
  AgentQuestionChoice,
  AgentQuestionObstacle,
  AgentTarget,
} from '@tsynapse/api';

import { sentence } from '@/features/nodes/capabilities';
import { comingTime } from '@/time/format-time';

import { effortsFor, fittingEffort } from '../efforts';
import { providerName } from '../names';
import { revealHidden } from '../text/plain-text';

import type { Answerer } from './answerer-store';

type Place = Pick<AgentQuestionChoice, 'nodeId' | 'provider'>;
type NameOf = (nodeId: string) => string;

export const isSamePlace = (one: Place, other: Place) =>
  one.nodeId === other.nodeId && one.provider === other.provider;

export function placeName({ nodeId, provider }: Place, nameOf: NameOf): string {
  return `${providerName(provider)} on ${revealHidden(nameOf(nodeId))}`;
}

const leftOf = ({ left }: AgentQuestionChoice) => (left === undefined ? '' : `${left}% left`);

export function whoAnswers(choice: AgentQuestionChoice, nameOf: NameOf): string {
  return [placeName(choice, nameOf), leftOf(choice)].filter(Boolean).join(', ');
}

export function whyThisPlace(choice: AgentQuestionChoice): string {
  return sentence([leftOf(choice), revealHidden(choice.reason)].filter(Boolean).join(', '));
}

export function obstacleLine(
  { nodeId, provider, message }: AgentQuestionObstacle,
  nameOf: NameOf,
): string {
  const place = provider ? placeName({ nodeId, provider }, nameOf) : revealHidden(nameOf(nodeId));
  return `${place}: ${sentence(revealHidden(message))}`;
}

export function whatToKnow(
  choices: readonly AgentQuestionChoice[],
  chosen: Answerer | undefined,
  nameOf: NameOf,
  now: number,
): string | undefined {
  const [first] = choices;
  if (!first) return undefined;
  if (chosen && !isSamePlace(first, chosen)) {
    const isUsedUp = choices.some((choice) => isSamePlace(choice, chosen));
    return `${placeName(chosen, nameOf)} ${isUsedUp ? 'has nothing left' : 'cannot answer'} now.`;
  }
  if (first.left !== 0) return undefined;
  const again = first.resetsAt ? `, and starts again ${comingTime(first.resetsAt, now)}` : '';
  return `Its limit is used up${again}.`;
}

export function effortFor(
  { model, effort }: Answerer,
  provider: Pick<AgentProvider, 'models' | 'efforts'> | undefined,
): string {
  const efforts = provider ? effortsFor(provider, model) : [];
  return fittingEffort(effort || (efforts[0] ?? ''), efforts);
}

export function targetOf(
  { nodeId, provider, effort: least }: AgentQuestionChoice,
  chosen: Answerer | undefined,
  offered: Pick<AgentProvider, 'models' | 'efforts'> | undefined,
): AgentTarget {
  const isChosen = chosen !== undefined && isSamePlace({ nodeId, provider }, chosen);
  const model = isChosen ? chosen.model : '';
  const effort = isChosen && (model || chosen.effort) ? effortFor(chosen, offered) : least;
  return {
    nodeId,
    provider,
    question: true,
    ...(model ? { model } : {}),
    ...(effort ? { effort } : {}),
  };
}
