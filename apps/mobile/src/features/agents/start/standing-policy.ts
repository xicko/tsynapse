import { t } from '@lingui/core/macro';

import { useSettings } from '@/features/settings/settings-queries';
import { useTellMissing } from '@/queries/missing-parts';

import { providerName, type ApprovalPolicy } from '../names';
import { markOf, policiesForNew, policyForNew, type PoliciesForNew } from '../policies-for-new';

import type { Choices } from './choices';
import type { LastStart } from './last-start-store';
import type { StartOption } from './start-options';

export type Standing = {
  readonly policies: readonly ApprovalPolicy[];
  readonly settings: PoliciesForNew;
  readonly mark: string;
};

const noSettings: PoliciesForNew = {};

function placesOf(options: readonly StartOption[], choices: Choices) {
  const chosen = Object.entries(choices).map(([nodeId, { provider }]) => ({ nodeId, provider }));
  if (chosen.length > 0) return chosen;
  return options.flatMap(({ node, agents }) =>
    agents.map(({ name }) => ({ nodeId: node.id, provider: name })),
  );
}

export function agentsOf(options: readonly StartOption[], choices: Choices): readonly string[] {
  return [...new Set(placesOf(options, choices).map(({ provider }) => provider))].sort();
}

export function useStanding(options: readonly StartOption[], choices: Choices): Standing {
  const { query, settings: known } = useSettings();
  useTellMissing(query, t`settings`);
  const settings: PoliciesForNew = known ?? noSettings;
  return {
    policies: policiesForNew(settings, placesOf(options, choices)),
    settings,
    mark: markOf(settings),
  };
}

export function isKeptByHub({ settings }: Standing): boolean {
  return settings.agentPolicies !== undefined;
}

export function cannotBeAuto(
  policy: ApprovalPolicy | undefined,
  { settings }: Standing,
  options: readonly StartOption[],
  choices: Choices,
): string | undefined {
  const lacking = options.flatMap(({ node, agents }) => {
    const chosen = agents.find(({ name }) => name === choices[node.id]?.provider);
    if (!chosen || chosen.offers?.includes('auto')) return [];
    const wanted = policy ?? policyForNew(settings, { nodeId: node.id, provider: chosen.name });
    return wanted === 'auto'
      ? [t`${{ providerName: providerName(chosen.name) }} on ${{ displayName: node.displayName }}`]
      : [];
  });
  if (lacking.length === 0) return undefined;
  return t`Update tsynapse and ${{ lacking: lacking.join(', ') }} for this. Until then the agent asks first.`;
}

export function chosenPolicy(
  { policy, mark }: LastStart,
  standing: Standing,
): ApprovalPolicy | undefined {
  if (policy && (mark === undefined || mark === standing.mark)) return policy;
  return standing.policies.length === 1 ? standing.policies[0] : undefined;
}

export function allowedPolicies(chosen: LastStart, standing: Standing): readonly ApprovalPolicy[] {
  const policy = chosenPolicy(chosen, standing);
  return policy ? [policy] : standing.policies;
}

export function policyToRemember(
  policy: ApprovalPolicy | undefined,
  { policies, mark }: Standing,
): Pick<LastStart, 'policy' | 'mark'> {
  const follows = policies.length === 1 && policies[0] === policy;
  return policy && !follows ? { policy, mark } : {};
}
