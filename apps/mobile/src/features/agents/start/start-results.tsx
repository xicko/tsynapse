import type { AgentSession } from '@tsynapse/api';
import { CheckCircle2, XCircle } from '@tamagui/lucide-icons';
import { Card } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Button, ScrollView, Text, View, XStack, YStack } from 'tamagui';

import { sessionHref } from '../agent-routes';
import { readingWidth } from '../bottom-bar';
import { folderName, providerName } from '../names';
import { PlainText } from '../text/plain-text-view';
import { useComputers } from '../use-computers';

type StartResultsProps = {
  readonly sessions: readonly AgentSession[];
  readonly onTryAgain: (failed: readonly AgentSession[]) => void;
};

function Result({ session, computer }: { session: AgentSession; computer: string }) {
  const failed = session.state === 'failed';
  return (
    <Card>
      <XStack gap="$3" items="center">
        <View shrink={0}>
          {failed ? <XCircle color="$red10" /> : <CheckCircle2 color="$green10" />}
        </View>
        <YStack flex={1} minW={0}>
          <Text fontWeight="600">{computer}</Text>
          <Text fontSize="$2" color="$color9">
            {`${folderName(session.directory)} · ${providerName(session.provider)}`}
          </Text>
        </YStack>
        <Button
          aria-label={`Open the session on ${computer} in ${folderName(session.directory)}`}
          onPress={() => router.push(sessionHref(session.id))}
        >
          Open
        </Button>
      </XStack>
      <PlainText fontSize="$2" color={failed ? '$red10' : '$green10'}>
        {failed ? `Did not start: ${session.failure ?? 'no reason given'}` : 'Started'}
      </PlainText>
    </Card>
  );
}

export function StartResults({ sessions, onTryAgain }: StartResultsProps) {
  const computers = useComputers();
  const failed = sessions.filter(({ state }) => state === 'failed');
  const started = sessions.length - failed.length;
  return (
    <ScrollView
      contentContainerStyle={{
        p: '$4',
        gap: '$3',
        maxW: readingWidth,
        width: '100%',
        self: 'center',
      }}
    >
      <Text role="status" fontSize="$5" fontWeight="600">
        {`${started} of ${sessions.length} started`}
      </Text>
      {sessions.map((session) => (
        <Result key={session.id} session={session} computer={computers.nameOf(session.nodeId)} />
      ))}
      {failed.length > 0 ? (
        <Button onPress={() => onTryAgain(failed)}>
          {failed.length === 1 ? 'Try the failed one again' : 'Try the failed ones again'}
        </Button>
      ) : null}
      <Button chromeless onPress={() => router.dismissTo('/agents')}>
        All agents
      </Button>
    </ScrollView>
  );
}
