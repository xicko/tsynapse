import { t } from '@lingui/core/macro';
import type { AgentHandOverRule, AgentSession } from '@tsynapse/api';

import { effortName } from '../efforts';
import { companyName, policyInShort, providerName } from '../names';

export type HandOverChoice = 'default' | 'on' | 'off';

export function handOverChoices(target: string) {
  return [
    { value: 'default', label: t`As in the settings` },
    { value: 'on', label: t`${providerName(target)} continues` },
    { value: 'off', label: t`Wait for the reset` },
  ] as const satisfies readonly { readonly value: HandOverChoice; readonly label: string }[];
}

export function choiceOf({ handOver }: AgentSession): HandOverChoice {
  return handOver?.choice ?? 'default';
}

export function readsWords(target: string): string {
  const [program, company] = [providerName(target), companyName(target)];
  return t`${program} then reads the prompts, the attachments and the last answers of the session, so they go to ${company}.`;
}

function readsThis(target: string): string {
  const [program, company] = [providerName(target), companyName(target)];
  return t`${program} then reads the prompts, the attachments and the last answers of this session, so they go to ${company}.`;
}

export function limitWords(choice: HandOverChoice, { enabled, target }: AgentHandOverRule): string {
  const reads = readsThis(target);
  if (choice === 'on') return `${reads} ${t`At most 3 times a day for one task.`}`;
  if (choice === 'off') return t`It continues by itself when the limit resets.`;
  if (!enabled) return t`The settings say that it waits for the reset.`;
  const program = providerName(target);
  return `${t`The settings say that ${program} continues.`} ${reads}`;
}

export function ruleWords({ model, effort, approvalPolicy }: AgentHandOverRule): string {
  return [
    model ?? t`Default model`,
    effort ? t`${effortName(effort)} effort` : undefined,
    approvalPolicy ? t`${policyInShort(approvalPolicy)} at most` : t`the rights of the session`,
  ]
    .filter(Boolean)
    .join(' · ');
}
