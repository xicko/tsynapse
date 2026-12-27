import { plural, t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { CheckCircle2, XCircle } from '@tamagui/lucide-icons';
import { Button, Card, endGoesBelow, Text, textBeforeAnEnd } from '@tsynapse/ui';
import { router } from 'expo-router';
import { ScrollView, View, XStack, YStack } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { PlainText } from '@/components/plain-text-view';

import { folderName, providerName } from '../names';
import { openSession } from '../open-agent';
import { useComputers } from '../use-computers';

type StartResultsProps = {
  readonly sessions: readonly AgentSession[];
  readonly onTryAgain: (failed: readonly AgentSession[]) => void;
};

function Result({ session, computer }: { session: AgentSession; computer: string }) {
  const failed = session.state === 'failed';
  return (
    <Card>
      <XStack {...endGoesBelow} columnGap="$3" items="center">
        <View shrink={0}>
          {failed ? <XCircle color="$dangerText" /> : <CheckCircle2 color="$successText" />}
        </View>
        <YStack {...textBeforeAnEnd()}>
          <Text fontWeight="600">{computer}</Text>
          <Text fontSize="$2" color="$textMuted">
            {`${folderName(session.directory)} · ${providerName(session.provider)}`}
          </Text>
        </YStack>
        <Button
          aria-label={t`Open the session on ${computer} in ${{ folderName: folderName(session.directory) }}`}
          onPress={() => openSession(session.id)}
        >{t`Open`}</Button>
      </XStack>
      <PlainText fontSize="$2" color={failed ? '$dangerText' : '$successText'}>
        {failed ? whyNot(session.failure) : t`Started`}
      </PlainText>
    </Card>
  );
}

const whyNot = (reason: string | undefined) =>
  reason ? t`Did not start: ${reason}` : t`Did not start: no reason given`;

export function StartResults({ sessions, onTryAgain }: StartResultsProps) {
  const computers = useComputers();
  const failed = sessions.filter(({ state }) => state === 'failed');
  const started = sessions.length - failed.length;
  return (
    <ScrollView>
      <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$3">
        <Text role="status" fontSize="$5" fontWeight="600">
          {t`${started} of ${{ count: sessions.length }} started`}
        </Text>
        {sessions.map((session) => (
          <Result key={session.id} session={session} computer={computers.nameOf(session.nodeId)} />
        ))}
        {failed.length > 0 ? (
          <Button onPress={() => onTryAgain(failed)}>
            {plural(failed.length, {
              one: 'Try the failed one again',
              other: 'Try the failed ones again',
            })}
          </Button>
        ) : null}
        <Button look="outline" onPress={() => router.dismissTo('/agents')}>{t`All agents`}</Button>
      </PageColumn>
    </ScrollView>
  );
}
