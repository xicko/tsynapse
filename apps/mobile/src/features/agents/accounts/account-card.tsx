import type { AgentAccount, Node } from '@tsynapse/api';
import { Card } from '@tsynapse/ui';
import { Text, XStack, YStack } from 'tamagui';

import { PlainText } from '../text/plain-text-view';

import { LimitBars } from './limit-bars';
import {
  ageShown,
  creditsShown,
  lacksShortLimit,
  placesShown,
  titleOf,
  whyWithout,
} from './limit-words';

type AccountCardProps = {
  readonly account: AgentAccount;
  readonly nodes: readonly Node[];
  readonly now: number;
};

export function AccountCard({ account, nodes, now }: AccountCardProps) {
  const { name = '', organization = '', limits, credits, measuredAt, places } = account;
  const age = ageShown(measuredAt, now);
  const failed = places.filter(({ state }) => state !== 'read');
  return (
    <Card gap="$3" testID="account">
      <YStack gap="$1">
        <XStack justify="space-between" items="baseline" gap="$3" flexWrap="wrap">
          <Text role="heading" fontWeight="600">
            {titleOf(account)}
          </Text>
          <Text fontSize="$2" color={age.isOld ? '$warningText' : '$textMuted'}>
            {age.text}
          </Text>
        </XStack>
        <PlainText fontSize="$2" color="$textMuted">
          {[name || 'It did not tell the name of the account', organization]
            .filter(Boolean)
            .join(' · ')}
        </PlainText>
      </YStack>
      <LimitBars limits={limits} now={now} />
      <YStack gap="$1">
        {lacksShortLimit(account) ? (
          <Text fontSize="$2" color="$textMuted">
            No 5-hour limit was told. Some plans have none.
          </Text>
        ) : null}
        {credits ? (
          <Text fontSize="$2" color="$textMuted">
            {creditsShown(credits, now)}
          </Text>
        ) : null}
        <PlainText fontSize="$2" color="$textMuted">
          {placesShown(places, nodes)}
        </PlainText>
        {failed.map((place) => (
          <PlainText key={place.nodeId} fontSize="$2" color="$warningText">
            {`${nodes.find(({ id }) => id === place.nodeId)?.displayName ?? 'A computer'}: ${whyWithout(place)}`}
          </PlainText>
        ))}
      </YStack>
    </Card>
  );
}
