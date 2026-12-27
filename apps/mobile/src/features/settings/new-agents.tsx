import type { Settings } from '@tsynapse/api';
import { MonitorCog, Plus } from '@tamagui/lucide-icons';
import { ChoiceGroup, Group, Row, Section } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { explains } from '@/explained/explained-sheet';
import { policies, providerName, type ApprovalPolicy } from '@/features/agents/names';
import { useComputers } from '@/features/agents/use-computers';

import { openComputerPolicy } from './computer-policy-sheet';
import type { SettingsChange } from './settings-change';

const agents = ['claude', 'codex'] as const;
const choices = policies.map(({ value, title }) => ({ value, label: title }));

const policyOf = (wanted: ApprovalPolicy) => policies.find(({ value }) => value === wanted);
const warningOf = (policy: ApprovalPolicy) =>
  policy === 'auto' ? policyOf(policy)?.explanation : undefined;

type NewAgentsProps = {
  readonly settings: Pick<Settings, 'agentPolicies' | 'agentPolicyExceptions'>;
  readonly waits: boolean;
  readonly onChange: (change: SettingsChange) => void;
};

export function NewAgents({ settings, waits, onChange }: NewAgentsProps) {
  const { agentPolicies = {}, agentPolicyExceptions = {} } = settings;
  const { nameOf } = useComputers();
  return (
    <Section label="New agent sessions" onInfo={explains('rights')}>
      <YStack gap="$4">
        {agents.map((agent) => {
          const policy = agentPolicies[agent] ?? 'ask';
          return (
            <ChoiceGroup
              key={agent}
              label={`What ${providerName(agent)} may do`}
              hint={waits ? 'Waits for the hub' : warningOf(policy)}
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
              icon={MonitorCog}
              onPress={() => openComputerPolicy(nodeId)}
            />
          ))}
          <Row
            title="Another choice for one computer"
            icon={Plus}
            onPress={() => openComputerPolicy()}
          />
        </Group>
      </YStack>
    </Section>
  );
}
