import type { AgentHandOverRule, AgentSession } from '@tsynapse/api';

import { effortName } from '../efforts';
import { policyInShort, providerName } from '../names';

export type HandOverChoice = 'default' | 'on' | 'off';

export function handOverChoices(target: string) {
  return [
    { value: 'default', label: 'As in the settings' },
    { value: 'on', label: `${providerName(target)} goes on` },
    { value: 'off', label: 'Wait for the reset' },
  ] as const satisfies readonly { readonly value: HandOverChoice; readonly label: string }[];
}

export function choiceOf({ handOver }: AgentSession): HandOverChoice {
  return handOver?.choice ?? 'default';
}

export function usualWords({ enabled, target }: AgentHandOverRule): string {
  return enabled
    ? `In the settings, ${providerName(target)} goes on.`
    : 'In the settings, it waits for the reset.';
}

export function ruleWords({ model, effort, approvalPolicy }: AgentHandOverRule): string {
  return [
    model ?? 'Default model',
    effort ? `${effortName(effort)} effort` : undefined,
    approvalPolicy ? `${policyInShort(approvalPolicy)} at most` : 'the rights of the session',
  ]
    .filter(Boolean)
    .join(' · ');
}
