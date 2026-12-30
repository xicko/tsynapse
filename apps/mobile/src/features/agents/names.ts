import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';

import { revealHidden } from '@/components/plain-text';

const providerNames: Readonly<Record<string, string>> = { claude: 'Claude Code', codex: 'Codex' };
export const knownProviders = Object.keys(providerNames);
const companyNames: Readonly<Record<string, string>> = { claude: 'Anthropic', codex: 'OpenAI' };

export type ApprovalPolicy = AgentSession['approvalPolicy'];

export const policies = [
  {
    value: 'ask',
    title: t`Ask me first`,
    name: t`Ask first`,
    word: t`Ask`,
    short: t`asks first`,
    explanation: t`Reads files, and asks before each change.`,
  },
  {
    value: 'edit',
    title: t`Change files on its own`,
    name: t`Change files`,
    word: t`Edit`,
    short: t`changes files on its own`,
    explanation: t`Changes files in its folder without asking. Codex also runs commands there.`,
  },
  {
    value: 'auto',
    title: t`Auto, with a safety check`,
    name: t`Auto`,
    word: t`Auto`,
    short: t`auto`,
    explanation: t`Runs commands without asking. Its safety check can be wrong.`,
  },
  {
    value: 'read_only',
    title: t`Only read`,
    name: t`Only read`,
    word: t`Read`,
    short: t`only reads`,
    explanation: t`Changes nothing and never asks.`,
  },
] as const satisfies readonly {
  readonly value: ApprovalPolicy;
  readonly title: string;
  readonly name: string;
  readonly word: string;
  readonly short: string;
  readonly explanation: string;
}[];

export function providerName(provider: string): string {
  return providerNames[provider] ?? provider;
}

export function companyName(provider: string): string {
  return companyNames[provider] ?? t`its maker`;
}

export function warningOf(policy: ApprovalPolicy | undefined): string | undefined {
  return policy === 'auto'
    ? policies.find(({ value }) => value === policy)?.explanation
    : undefined;
}

export function policyAsChoice({ value, title }: (typeof policies)[number]) {
  return { value, label: title, explanation: warningOf(value) };
}

export function policyNames(policy: ApprovalPolicy) {
  return policies.find(({ value }) => value === policy) ?? { name: policy, word: policy };
}

export function policyInShort(policy: ApprovalPolicy): string {
  return policies.find(({ value }) => value === policy)?.short ?? policy;
}

type Running = Pick<AgentSession, 'approvalPolicy' | 'provider' | 'runningPolicy' | 'withoutAuto'>;

function whyNotAuto({ provider, withoutAuto }: Running): string {
  switch (withoutAuto) {
    case 'model':
      return t`this model has no Auto`;
    case 'program':
      return t`${{ providerName: providerName(provider) }} on this computer needs an update for Auto`;
    case 'computer':
      return t`tsynapse on this computer needs an update for Auto`;
    case 'steps':
      return t`this computer protects dangerous steps`;
    case 'refused':
    case undefined:
      return t`${{ providerName: providerName(provider) }} offers no Auto here`;
  }
}

export function insteadOfAuto(session: Running): string | undefined {
  const { runningPolicy } = session;
  if (!runningPolicy) return undefined;
  const does = {
    ask: t`Asks`,
    edit: t`Asks outside of its folder`,
    read_only: t`Only reads`,
  } as const;
  return t`${{ does: does[runningPolicy] }}, because ${{ why: whyNotAuto(session) }}`;
}

const shortReasons = {
  model: () => t`this model has no Auto`,
  program: ({ provider }: Running) =>
    t`${{ providerName: providerName(provider) }} needs an update`,
  computer: () => t`tsynapse needs an update`,
  steps: () => t`dangerous steps are protected`,
  refused: () => t`no Auto here`,
} as const;

export function insteadOfAutoInShort(session: Running): string | undefined {
  const { runningPolicy, withoutAuto = 'refused' } = session;
  if (!runningPolicy) return undefined;
  const does = { ask: t`Asks`, edit: t`Changes files`, read_only: t`Only reads` } as const;
  return `${does[runningPolicy]}: ${shortReasons[withoutAuto](session)}`;
}

export function folderName(directory: string): string {
  const parts = directory.split(/[/\\]/).filter(Boolean);
  return revealHidden(parts.at(-1) ?? directory);
}

export function workplaceName({
  question,
  directory,
}: Pick<AgentSession, 'question' | 'directory'>): string {
  return question ? t`Question` : folderName(directory);
}
