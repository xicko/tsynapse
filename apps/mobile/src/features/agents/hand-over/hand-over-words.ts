import type { AgentHandOverRule, AgentSession } from '@tsynapse/api';

import { effortName } from '../efforts';
import { companyName, policyInShort, providerName } from '../names';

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

export function readsWords(target: string, session = 'the session'): string {
  return `${providerName(target)} then reads the prompts, the attachments and the last answers of ${session}, so they go to ${companyName(target)}.`;
}

export function limitWords(choice: HandOverChoice, { enabled, target }: AgentHandOverRule): string {
  const reads = readsWords(target, 'this session');
  if (choice === 'on') return `${reads} At most 3 times a day for one task.`;
  if (choice === 'off') return 'It goes on by itself when the limit resets.';
  return enabled
    ? `In the settings, ${providerName(target)} goes on. ${reads}`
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
