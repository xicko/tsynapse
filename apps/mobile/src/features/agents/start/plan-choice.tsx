import { FieldNote, Group, Reveal, SwitchRow } from '@tsynapse/ui';

import { providerName, type ApprovalPolicy } from '../names';

import type { Choices } from './choices';
import type { StartOption } from './start-options';

function agentsThatPlan(options: readonly StartOption[]) {
  return options.flatMap(({ agents }) => agents.filter(({ plans }) => plans));
}

export function canPlanFirst(
  policies: readonly ApprovalPolicy[],
  options: readonly StartOption[],
): boolean {
  return !policies.includes('read_only') && agentsThatPlan(options).length > 0;
}

function cannotPlan(options: readonly StartOption[], choices: Choices): string | undefined {
  const names = options.flatMap(({ node, agents }) => {
    const chosen = agents.find(({ name }) => name === choices[node.id]?.provider);
    return chosen && !chosen.plans ? [`${providerName(chosen.name)} on ${node.displayName}`] : [];
  });
  return names.length > 0
    ? `Not possible yet with ${names.join(', ')}. Update tsyn there.`
    : undefined;
}

type PlanChoiceProps = {
  readonly policies: readonly ApprovalPolicy[];
  readonly options: readonly StartOption[];
  readonly choices: Choices;
  readonly planFirst: boolean;
  readonly onChange: (planFirst: boolean) => void;
};

export function PlanChoice({ policies, options, choices, planFirst, onChange }: PlanChoiceProps) {
  return (
    <Reveal open={canPlanFirst(policies, options)} inGap="$4">
      <Group>
        <SwitchRow
          label="Plan first"
          hint="It shows you a plan, and changes nothing before you approve it."
          value={planFirst}
          onChange={onChange}
        />
      </Group>
      <FieldNote error={planFirst ? cannotPlan(options, choices) : undefined} />
    </Reveal>
  );
}
