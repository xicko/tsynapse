import { t } from '@lingui/core/macro';
import type { AgentAccount, Node } from '@tsynapse/api';
import { Card, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { PlainText } from '@/components/plain-text-view';

import { lastsForDays } from '../days/day-lines';
import { DaysFold } from '../days/days-fold';
import { LimitDays } from '../days/limit-days';

import { LimitBars } from './limit-bars';
import {
  ageShown,
  creditsShown,
  lacksShortLimit,
  placesShown,
  titleOf,
  whyNot,
} from './limit-words';

type AccountCardProps = {
  readonly account: AgentAccount;
  readonly nodes: readonly Node[] | undefined;
  readonly now: number;
};

export function AccountCard({ account, nodes, now }: AccountCardProps) {
  const { name = '', organization = '', credits, measuredAt, places } = account;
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
          {[name || t`Account name not known`, organization].filter(Boolean).join(' · ')}
        </PlainText>
      </YStack>
      <LimitBars account={account} now={now} />
      {account.limits.some(lastsForDays) ? (
        <DaysFold head={t`Used in the last 7 days`}>
          <LimitDays account={account} />
        </DaysFold>
      ) : null}
      <YStack gap="$1">
        {lacksShortLimit(account) ? (
          <Text fontSize="$2" color="$textMuted">{t`No 5-hour limit is known.`}</Text>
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
            {whyNot(place, nodes)}
          </PlainText>
        ))}
      </YStack>
    </Card>
  );
}
