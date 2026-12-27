import { t } from '@lingui/core/macro';
import { Reveal, Text } from '@tsynapse/ui';
import { useIsFocused } from 'expo-router';
import { YStack } from 'tamagui';

import { useNow } from '@/time/use-now';

import { AccountLimits } from './account-limits';
import { useAccountAt } from './account-queries';
import { whyWithout } from './limit-words';

type LimitsHereProps = { readonly nodeId: string; readonly provider: string };

export function LimitsHere({ nodeId, provider }: LimitsHereProps) {
  const { account, place } = useAccountAt(nodeId, provider, useIsFocused());
  const now = useNow();
  const isUnread = place !== undefined && place.state !== 'read' && place.state !== 'logged_out';
  return (
    <Reveal open={account !== undefined || isUnread} inGap="$2">
      <YStack role="group" aria-label={t`Limits of this account`} px="$2" py="$1" gap="$2">
        {account ? <AccountLimits account={account} now={now} /> : null}
        {isUnread ? (
          <Text fontSize="$2" color="$textMuted">
            {whyWithout(place)}
          </Text>
        ) : null}
      </YStack>
    </Reveal>
  );
}
