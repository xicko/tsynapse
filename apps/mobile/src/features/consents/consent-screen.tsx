import { t } from '@lingui/core/macro';
import { Check, X } from '@tamagui/lucide-icons';
import type { Consent } from '@tsynapse/api';
import { Button, Spoken, Text } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { Platform, ScrollView } from 'react-native';
import { View, YStack } from 'tamagui';

import { Fact, Facts } from '@/components/facts';
import { Notice } from '@/components/notice';
import { columnStyle, pageEdge, spaceBelow } from '@/components/page-column';
import { PlainText } from '@/components/plain-text-view';
import { AnswerRow } from '@/features/agents/approvals/answer-row';
import { doubleTap, inParts } from '@/features/agents/approvals/request';
import { useReadToEnd } from '@/features/agents/approvals/use-read-to-end';
import { BottomBar, PageWithBar } from '@/features/agents/bottom-bar';
import { useOpenFor } from '@/features/agents/use-open-for';
import { PhoneNote } from '@/features/approvers/phone-note';
import { useIsOnComputer, useNeedsPhone } from '@/features/approvers/use-approvers';
import { failureMessage } from '@/hub/failure';
import { PageTitle } from '@/navigation/details/page-title';
import { QueryView } from '@/queries/query-view';

import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { useConsent, useDecideConsent, useEndConsent } from './consent-queries';

const focusable = Platform.OS === 'web' ? { tabIndex: 0 as const } : {};

function outcomeOf({ state, decidedBy }: Consent): string {
  switch (state) {
    case 'allowed':
    case 'used':
      return decidedBy ? t`Allowed on ${decidedBy}` : t`Allowed`;
    case 'denied':
      return decidedBy ? t`Denied on ${decidedBy}` : t`Denied`;
    case 'expired':
      return t`Nobody answered in time. The computer can ask again.`;
    case 'over':
      return t`This approval has ended.`;
    case 'waiting':
      return '';
  }
}

function ConsentBar({
  consent,
  reachedEnd,
}: {
  readonly consent: Consent;
  readonly reachedEnd: boolean;
}) {
  const { mutate, isPending, variables, error } = useDecideConsent(consent.id);
  const approvers = useNeedsPhone();
  const ready = useOpenFor(doubleTap);
  const isOnComputer = useIsOnComputer();
  const isForPhones = consent.onlyPhone === true && isOnComputer;
  const isElsewhere = approvers !== undefined || isForPhones;
  const mayAllow = ready && reachedEnd && !isElsewhere;
  return (
    <YStack gap="$2">
      {error ? (
        <Notice
          tone="error"
          title={t`Your answer was not confirmed`}
          message={failureMessage(error)}
        />
      ) : null}
      {approvers ? <PhoneNote approvers={approvers} wasSent={false} /> : null}
      {isForPhones && !approvers ? (
        <Text fontSize="$2" color="$color">
          {t`Only a phone or tablet can allow this. Open the message there.`}
        </Text>
      ) : null}
      {reachedEnd || isElsewhere ? null : (
        <Text fontSize="$2" color="$color">
          {t`Read the request to its end to allow it.`}
        </Text>
      )}
      <AnswerRow
        until={consent.expiresAt}
        first={
          <Button
            look="outline"
            px="$2"
            icon={X}
            disabled={isPending || !ready}
            busy={isPending && variables === 'deny'}
            onPress={() => mutate('deny')}
          >
            {t`Deny`}
          </Button>
        }
        second={
          isElsewhere ? null : (
            <Button
              key={mayAllow ? 'allow' : 'allow later'}
              look="primary"
              px="$2"
              icon={Check}
              disabled={isPending || !mayAllow}
              busy={isPending && variables === 'allow'}
              onPress={() => mutate('allow')}
            >
              {t`Allow`}
            </Button>
          )
        }
      />
    </YStack>
  );
}

function EndNow({ consent }: { readonly consent: Consent }) {
  const now = useNow();
  const { mutate, isPending } = useEndConsent(consent.id);
  return (
    <YStack gap="$2">
      <Text color="$textMuted">{t`It counts until ${{ time: clockTime(consent.expiresAt, now) }}.`}</Text>
      <Button icon={X} busy={isPending} disabled={isPending} onPress={() => mutate()}>
        {t`End it now`}
      </Button>
    </YStack>
  );
}

function ConsentPage({ consent }: { readonly consent: Consent }) {
  const { reachedEnd, scroller, endMarker } = useReadToEnd();
  return (
    <PageWithBar head={<PageTitle>{t`Request`}</PageTitle>}>
      <ScrollView
        {...scroller}
        {...focusable}
        testID="consent"
        contentContainerStyle={{
          ...columnStyle('text'),
          paddingTop: pageEdge,
          paddingBottom: spaceBelow,
        }}
      >
        <YStack gap="$4" pb="$4">
          <Text fontSize="$5" fontWeight="600">
            {consent.says}
          </Text>
          <Facts>
            <Fact label={t`Asked by`} icon="computer">
              {consent.deviceName}
            </Fact>
          </Facts>
          {consent.detail ? (
            <YStack
              p="$3"
              rounded="$4"
              bg="$surface"
              borderWidth="$line.hairline"
              borderColor="$borderColor"
            >
              {inParts(consent.detail).map((part, index) => (
                <PlainText key={index} code fontSize="$2">
                  {part}
                </PlainText>
              ))}
            </YStack>
          ) : null}
          <Text color="$textMuted">
            {consent.lastsSeconds
              ? t`Allow it only if you started this on that computer just now. You can end it on the page Security.`
              : t`Allow it only if you started this on that computer just now. It counts once.`}
          </Text>
        </YStack>
        <View {...endMarker} />
      </ScrollView>
      <BottomBar leavesRoom>
        {consent.state === 'waiting' ? (
          <ConsentBar consent={consent} reachedEnd={reachedEnd} />
        ) : (
          <Spoken role="status">
            <Text fontWeight="600">{outcomeOf(consent)}</Text>
          </Spoken>
        )}
        {consent.lastsSeconds && consent.state === 'allowed' ? <EndNow consent={consent} /> : null}
      </BottomBar>
    </PageWithBar>
  );
}

export function ConsentScreen() {
  const { consentId } = useLocalSearchParams<{ consentId: string }>();
  return (
    <View flex={1} bg="$background">
      <QueryView
        key={consentId}
        query={useConsent(consentId)}
        loading={t`Loading the request…`}
        failed={t`Could not load the request`}
      >
        {(consent) => <ConsentPage consent={consent} />}
      </QueryView>
    </View>
  );
}
