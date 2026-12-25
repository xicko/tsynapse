import type { Settings } from '@tsynapse/api';
import { MonitorCog, Plus } from '@tamagui/lucide-icons';
import { ChoiceGroup, Group, Row, Section } from '@tsynapse/ui';
import { Text, YStack } from 'tamagui';

import { policies, providerName, type ApprovalPolicy } from '@/features/agents/names';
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
    <Section label="New agent sessions">
      <YStack gap="$4">
        {agents.map((agent) => {
          const policy = agentPolicies[agent] ?? 'ask';
          return (
            <ChoiceGroup
              key={agent}
              label={`What ${providerName(agent)} may do`}
              hint={waits ? 'Waits for the hub' : policyOf(policy)?.explanation}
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
        <Text fontSize="$2" color="$textMuted">
          Sessions that exist keep what they have. You can choose something else for each new one.
        </Text>
      </YStack>
    </Section>
  );
}
