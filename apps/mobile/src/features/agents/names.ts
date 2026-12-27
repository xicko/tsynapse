import type { AgentSession } from '@tsynapse/api';

import { revealHidden } from './text/plain-text';

const providerNames: Readonly<Record<string, string>> = { claude: 'Claude Code', codex: 'Codex' };
const companyNames: Readonly<Record<string, string>> = { claude: 'Anthropic', codex: 'OpenAI' };

export type ApprovalPolicy = AgentSession['approvalPolicy'];

export const policies = [
  {
    value: 'ask',
    title: 'Ask me first',
    short: 'asks first',
    explanation: 'Looks around and asks before each change.',
  },
  {
    value: 'edit',
    title: 'Change files on its own',
    short: 'changes files on its own',
    explanation: 'Changes files in its folder without asking. It asks for everything beyond that.',
  },
  {
    value: 'auto',
    title: 'Auto, with a safety check',
    short: 'auto',
    explanation: 'Runs commands without asking. Its safety check can be wrong.',
  },
  {
    value: 'read_only',
    title: 'Only read',
    short: 'only reads',
    explanation: 'Changes nothing and never asks.',
  },
] as const satisfies readonly {
  readonly value: ApprovalPolicy;
  readonly title: string;
  readonly short: string;
  readonly explanation: string;
}[];

export function providerName(provider: string): string {
  return providerNames[provider] ?? provider;
}

export function companyName(provider: string): string {
  return companyNames[provider] ?? 'its maker';
}

export function warningOf(policy: ApprovalPolicy | undefined): string | undefined {
  return policy === 'auto'
    ? policies.find(({ value }) => value === policy)?.explanation
    : undefined;
}

export function policyAsChoice({ value, title }: (typeof policies)[number]) {
  return { value, label: title, explanation: warningOf(value) };
}

export function policyInShort(policy: ApprovalPolicy): string {
  return policies.find(({ value }) => value === policy)?.short ?? policy;
}

type Running = Pick<AgentSession, 'approvalPolicy' | 'provider' | 'runningPolicy' | 'withoutAuto'>;

function whyNotAuto({ provider, withoutAuto }: Running): string {
  switch (withoutAuto) {
    case 'model':
      return 'this model has no Auto';
    case 'program':
      return `${providerName(provider)} on this computer needs an update for Auto`;
    case 'computer':
      return 'tsynapse on this computer needs an update for Auto';
    case 'refused':
    case undefined:
      return `${providerName(provider)} offers no Auto here`;
  }
}

export function insteadOfAuto(session: Running): string | undefined {
  const { runningPolicy } = session;
  if (!runningPolicy) return undefined;
  const does = { ask: 'Asks', edit: 'Asks beyond its folder', read_only: 'Only reads' } as const;
  return `${does[runningPolicy]}, because ${whyNotAuto(session)}`;
}

const shortReasons = {
  model: () => 'this model has no Auto',
  program: ({ provider }: Running) => `${providerName(provider)} needs an update`,
  computer: () => 'tsynapse needs an update',
  refused: () => 'no Auto here',
} as const;

export function insteadOfAutoInShort(session: Running): string | undefined {
  const { runningPolicy, withoutAuto = 'refused' } = session;
  if (!runningPolicy) return undefined;
  const does = { ask: 'Asks', edit: 'Changes files', read_only: 'Only reads' } as const;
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
  return question ? 'Question' : folderName(directory);
}
