import type { Settings } from '@tsynapse/api';

import type { ApprovalPolicy } from './names';

type Place = { readonly nodeId: string; readonly provider: string };

export type PoliciesForNew = Partial<Pick<Settings, 'agentPolicies' | 'agentPolicyExceptions'>>;

export function policyForNew(
  { agentPolicies = {}, agentPolicyExceptions = {} }: PoliciesForNew,
  { nodeId, provider }: Place,
): ApprovalPolicy {
  return agentPolicyExceptions[nodeId] ?? agentPolicies[provider] ?? 'ask';
}

export function policiesForNew(
  settings: PoliciesForNew,
  places: readonly Place[],
): readonly ApprovalPolicy[] {
  if (places.length === 0) return ['ask'];
  return [...new Set(places.map((place) => policyForNew(settings, place)))];
}

export function markOf({ agentPolicies = {}, agentPolicyExceptions = {} }: PoliciesForNew): string {
  const sorted = (policies: object) =>
    Object.entries(policies).sort(([left], [right]) => (left < right ? -1 : 1));
  return JSON.stringify([sorted(agentPolicies), sorted(agentPolicyExceptions)]);
}
