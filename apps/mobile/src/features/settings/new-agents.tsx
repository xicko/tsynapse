import { t } from '@lingui/core/macro';
import type { Settings } from '@tsynapse/api';
import { ChoiceGroup, Group, Row, Section } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { explains } from '@/explained/explained-sheet';
import { policies, providerName, warningOf, type ApprovalPolicy } from '@/features/agents/names';
import { useComputers } from '@/features/agents/use-computers';

import { openComputerPolicy } from './computer-policy-sheet';
import type { SettingsChange } from './settings-change';

const agents = ['claude', 'codex'] as const;
const choices = policies.map(({ value, title }) => ({ value, label: title }));

const policyOf = (wanted: ApprovalPolicy) => policies.find(({ value }) => value === wanted);

type NewAgentsProps = {
  readonly settings: Pick<Settings, 'agentPolicies' | 'agentPolicyExceptions'>;
  readonly waits: boolean;
  readonly onChange: (change: SettingsChange) => void;
};

export function NewAgents({ settings, waits, onChange }: NewAgentsProps) {
  const { agentPolicies = {}, agentPolicyExceptions = {} } = settings;
  const { nameOf } = useComputers();
  return (
    <Section label={t`New agent sessions`} onInfo={explains('rights')}>
      <YStack gap="$4">
        {agents.map((agent) => {
          const policy = agentPolicies[agent] ?? 'ask';
          const provider = providerName(agent);
          return (
            <ChoiceGroup
              key={agent}
              label={t`What ${provider} may do`}
              hint={waits ? t`Waits for the hub` : warningOf(policy)}
              choices={choices}
              selected={policy}
              onSelect={(chosen) => {
                if (chosen !== policy) onChange({ agentPolicies: { [agent]: chosen } });
              }}
            />
          );
        })}
        <Group>
          {Object.entries(agentPolicyExceptions).map(([nodeId, policy]) => (
            <Row
              key={nodeId}
              title={nameOf(nodeId)}
              detail={policyOf(policy)?.title}
              icon="oneComputer"
              onPress={() => openComputerPolicy(nodeId)}
            />
          ))}
          <Row title={t`Choose for a computer`} icon="add" onPress={() => openComputerPolicy()} />
        </Group>
      </YStack>
    </Section>
  );
}
