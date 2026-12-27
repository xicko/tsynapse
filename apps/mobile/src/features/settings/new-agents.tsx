import { t } from '@lingui/core/macro';
import type { Settings } from '@tsynapse/api';
import { ChoiceGroup, Section } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { explains } from '@/explained/explained-sheet';
import { policies, providerName, warningOf } from '@/features/agents/names';

import { NewAgentsByComputer } from './new-agents-by-computer';
import type { SettingsChange } from './settings-change';

const agents = ['claude', 'codex'] as const;
const choices = policies.map(({ value, title }) => ({ value, label: title }));

type NewAgentsProps = {
  readonly settings: Pick<Settings, 'agentPolicies' | 'agentPolicyExceptions'>;
  readonly waits: boolean;
  readonly onChange: (change: SettingsChange) => void;
};

export function NewAgents({ settings, waits, onChange }: NewAgentsProps) {
  const { agentPolicies = {}, agentPolicyExceptions = {} } = settings;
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
        <NewAgentsByComputer
          exceptions={agentPolicyExceptions}
          onForget={(nodeId) => onChange({ agentPolicyExceptions: { [nodeId]: 'default' } })}
        />
      </YStack>
    </Section>
  );
}
