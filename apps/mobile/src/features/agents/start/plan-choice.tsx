import { FieldNote, Group, Reveal, SwitchRow } from '@tsynapse/ui';

import { providerName, type ApprovalPolicy } from '../names';

import type { Choices } from './choices';
import type { StartOption } from './start-options';

function canPlanFirst(
  policies: readonly ApprovalPolicy[],
  options: readonly StartOption[],
): boolean {
  return (
    !policies.includes('read_only') &&
    options.some(({ agents, sleeps }) => sleeps || agents.some(({ plans }) => plans))
  );
}

function cannotPlan(options: readonly StartOption[], choices: Choices): string | undefined {
  const names = options.flatMap(({ node, agents }) => {
    const chosen = agents.find(({ name }) => name === choices[node.id]?.provider);
    return chosen && !chosen.plans ? [`${providerName(chosen.name)} on ${node.displayName}`] : [];
  });
  return names.length > 0
    ? `Not possible yet with ${names.join(', ')}. Update tsynapse there.`
    : undefined;
}

type PlanWish = {
  readonly policies: readonly ApprovalPolicy[];
  readonly options: readonly StartOption[];
  readonly choices: Choices;
  readonly planFirst: boolean;
};

export function planProblem(wish: PlanWish): string | undefined {
  const { policies, options, choices, planFirst } = wish;
  return planFirst && !policies.includes('read_only') ? cannotPlan(options, choices) : undefined;
}

export function asksForPlan(wish: PlanWish): boolean {
  const { policies, options, planFirst } = wish;
  return planFirst && (canPlanFirst(policies, options) || planProblem(wish) !== undefined);
}

type PlanChoiceProps = PlanWish & {
  readonly awaited: boolean;
  readonly onChange: (planFirst: boolean) => void;
};

export function PlanChoice({ awaited, onChange, ...wish }: PlanChoiceProps) {
  const { policies, options, planFirst } = wish;
  const staysWhileAwaited = awaited && !policies.includes('read_only');
  const open = canPlanFirst(policies, options) || asksForPlan(wish) || staysWhileAwaited;
  return (
    <Reveal open={open} inGap="$4">
      <Group>
        <SwitchRow
          label="Plan first"
          hint="It shows you a plan, and changes nothing before you approve it."
          value={planFirst}
          onChange={onChange}
        />
      </Group>
      <FieldNote error={planProblem(wish)} />
    </Reveal>
  );
}
