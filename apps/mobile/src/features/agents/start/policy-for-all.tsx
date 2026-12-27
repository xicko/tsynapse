import { Bookmark } from '@tamagui/lucide-icons';
import { Button, Swap, Text } from '@tsynapse/ui';
import { View } from 'tamagui';

import { useChangeSettings } from '@/features/settings/settings-queries';

import { providerName, type ApprovalPolicy } from '../names';
import type { PoliciesForNew } from '../policies-for-new';

type PolicyForAllProps = {
  readonly policy: ApprovalPolicy;
  readonly agents: readonly string[];
  readonly settings: PoliciesForNew;
};

export function PolicyForAll({ policy, agents, settings }: PolicyForAllProps) {
  const { agentPolicies = {}, agentPolicyExceptions = {} } = settings;
  const { mutate } = useChangeSettings();
  const names = agents.map(providerName).join(' and ');
  const isStanding = agents.every((agent) => (agentPolicies[agent] ?? 'ask') === policy);
  const hasExceptions = Object.keys(agentPolicyExceptions).length > 0;
  const keep = () =>
    mutate({ agentPolicies: Object.fromEntries(agents.map((agent) => [agent, policy])) });
  return (
    <View minH="$true" justify="center">
      <Swap at={isStanding ? 'kept' : 'offered'}>
        {isStanding ? (
          <Text px="$2" fontSize="$2" color="$textMuted">
            {`Every new session of ${names} starts this way${hasExceptions ? ', except on computers with a choice of their own' : ''}.`}
          </Text>
        ) : (
          <Button look="outline" self="flex-start" icon={Bookmark} onPress={keep}>
            {`Use this for every new session of ${names}`}
          </Button>
        )}
      </Swap>
    </View>
  );
}
