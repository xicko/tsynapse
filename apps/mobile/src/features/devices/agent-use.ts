import type { DeviceConfig } from '@tsynapse/api';

export type AgentUse = NonNullable<DeviceConfig['agentUse']>;

export const agentUses = [
  {
    value: 'ask',
    title: 'Ask me first',
    explanation: 'Agents see it in their list. You are asked each time before one wakes it.',
  },
  {
    value: 'allow',
    title: 'Use it without asking',
    explanation: 'Agents see it and may wake it when their task needs it.',
  },
  {
    value: 'never',
    title: 'Nothing',
    explanation: 'Agents do not see it.',
  },
] as const satisfies readonly {
  readonly value: AgentUse;
  readonly title: string;
  readonly explanation: string;
}[];

export function agentUseTitle(use: AgentUse): string | undefined {
  return agentUses.find(({ value }) => value === use)?.title;
}
