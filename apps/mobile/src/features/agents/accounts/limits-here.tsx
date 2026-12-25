import { Reveal } from '@tsynapse/ui';
import { useIsFocused } from 'expo-router';
import { Text, YStack } from 'tamagui';

import { useNow } from '@/time/use-now';

import { useAccountAt } from './account-queries';
import { LimitBars } from './limit-bars';
import { ageShown, titleOf, whyWithout } from './limit-words';

type LimitsHereProps = { readonly nodeId: string; readonly provider: string };

export function LimitsHere({ nodeId, provider }: LimitsHereProps) {
  const { account, place } = useAccountAt(nodeId, provider, useIsFocused());
  const now = useNow();
  const age = account && ageShown(account.measuredAt, now);
  const isUnread = place !== undefined && place.state !== 'read' && place.state !== 'logged_out';
  return (
    <Reveal open={account !== undefined || isUnread} inGap="$2">
      <YStack role="group" aria-label="Limits of this account" px="$2" py="$1" gap="$2">
        {account && age ? (
          <>
            <Text fontSize="$2" color={age.isOld ? '$warningText' : '$textMuted'}>
              {`${titleOf(account)} · ${age.text}`}
            </Text>
            <LimitBars limits={account.limits} now={now} />
          </>
        ) : null}
        {isUnread ? (
          <Text fontSize="$2" color="$textMuted">
            {whyWithout(place)}
          </Text>
        ) : null}
      </YStack>
    </Reveal>
  );
}
