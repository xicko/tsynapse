import type { AgentLoadLimit, Settings } from '@tsynapse/api';

import { paused } from '@/features/agents/load/limit-words';

type Exceptions = NonNullable<Settings['agentPolicyExceptions']>;

export type SettingPlan = {
  readonly limit: number | undefined;
  readonly policy: Exceptions[string] | undefined;
};

export function settingsFor(
  source: string,
  target: string,
  limits: readonly AgentLoadLimit[] = [],
  exceptions: Exceptions = {},
): SettingPlan {
  const limitOf = (nodeId: string) => limits.find((one) => one.nodeId === nodeId)?.percent;
  const limit = limitOf(source);
  const policy = exceptions[source];
  return {
    limit: limit === paused || limit === limitOf(target) ? undefined : limit,
    policy: policy === exceptions[target] ? undefined : policy,
  };
}
