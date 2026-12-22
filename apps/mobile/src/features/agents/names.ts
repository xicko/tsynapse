import type { AgentSession, Node } from '@tsynapse/api';

import { revealHidden } from './text/plain-text';

const providerNames: Readonly<Record<string, string>> = { claude: 'Claude Code', codex: 'Codex' };

export type ApprovalPolicy = AgentSession['approvalPolicy'];

export const policies = [
  {
    value: 'ask',
    title: 'Ask me first',
    short: 'asks first',
    explanation: 'Looks around on its own and asks you before it changes anything.',
  },
  {
    value: 'edit',
    title: 'Change files on its own',
    short: 'changes files on its own',
    explanation:
      'Changes files in its folder without asking and asks you before anything beyond that.',
  },
  {
    value: 'read_only',
    title: 'Only read',
    short: 'only reads',
    explanation: 'Reads and answers. It changes nothing and never asks.',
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

export function policyInShort(policy: ApprovalPolicy): string {
  return policies.find(({ value }) => value === policy)?.short ?? policy;
}

export function computerName({ name }: Pick<Node, 'name'>): string {
  return name.split('.')[0] || name;
}

export function folderName(directory: string): string {
  const parts = directory.split(/[/\\]/).filter(Boolean);
  return revealHidden(parts.at(-1) ?? directory);
}
