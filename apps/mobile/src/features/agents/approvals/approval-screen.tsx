import { Button, Swap } from '@tsynapse/ui';
import type { AgentApproval, AgentSession } from '@tsynapse/api';
import { useLocalSearchParams } from 'expo-router';
import { Platform, ScrollView } from 'react-native';
import { Text, View, YStack } from 'tamagui';

import { columnStyle, pageEdge, spaceBelow } from '@/components/page-column';
import { failureMessage } from '@/hub/failure';
import { KeyboardFrame } from '@/keyboard/keyboard-frame';
import { BesideList } from '@/navigation/details/beside-list';
import { PageTitle } from '@/navigation/details/page-title';
import { QueryView } from '@/queries/query-view';

import { BottomBar } from '../bottom-bar';
import { Fact, Facts } from '../facts';
import { providerName } from '../names';
import { Notice } from '../notice';
import { returnToSession } from '../open-agent';
import { useSession } from '../sessions/session-queries';
import { PlainText } from '../text/plain-text-view';
import { useComputers } from '../use-computers';
import { useOpenFor } from '../use-open-for';

import { useApproval, useDecide, wasAnsweredBefore } from './approval-queries';
import { DecisionBar } from './decision-bar';
import { OutcomeBar } from './outcome-bar';
import { inParts, isCut, requestSize } from './request';
import { useReadToEnd } from './use-read-to-end';

const splitRequest = 'This is too long for me to read before I allow it. Do it in smaller steps.';
const doubleTap = 1_000;
const focusable = Platform.OS === 'web' ? { tabIndex: 0 as const } : {};

type RequestProps = { readonly approval: AgentApproval; readonly session: AgentSession };

function Request({ summary }: { readonly summary: string }) {
  const size = requestSize(summary);
  return (
    <YStack gap="$2">
      <Text role="heading" fontSize="$3" color="$textMuted">
        {size ? `The whole request, ${size}` : 'The whole request'}
      </Text>
      <YStack p="$3" rounded="$4" bg="$surface" borderWidth={1} borderColor="$borderColor">
        {summary === '' ? (
          <Text color="$textMuted">The request has no arguments.</Text>
        ) : (
          inParts(summary).map((part, index) => (
            <PlainText key={index} code fontSize="$2">
              {part}
            </PlainText>
          ))
        )}
      </YStack>
    </YStack>
  );
}

function ApprovalRequest({ approval, session }: RequestProps) {
  const computers = useComputers();
  const { reachedEnd, scroller, endMarker } = useReadToEnd();
  const ready = useOpenFor(doubleTap);
  const decide = useDecide(approval.id);
  const pending = approval.status === 'pending';
  const cut = isCut(approval.summary);
  const computer = computers.get(session.nodeId);
  const unknown = !computer && !computers.loading;
  const away = computer?.connected === false;
  const name = computers.nameOf(session.nodeId);

  const blocked = () => {
    if (cut) return 'It is too long to show here in full, so it can only be denied.';
    if (computers.loading) return 'Looking up which computer asks…';
    if (unknown) return 'Without the computer it can only be denied.';
    if (away) return `${name} is not connected and cannot hear a yes. A no waits for it.`;
    if (!reachedEnd || !ready) return 'Read the request to its end to allow it.';
    return undefined;
  };

  return (
    <KeyboardFrame>
      <PageTitle>Request</PageTitle>
      <ScrollView
        {...scroller}
        {...focusable}
        testID="approval-request"
        keyboardShouldPersistTaps="handled"
        contentContainerStyle={{
          ...columnStyle('text'),
          paddingTop: pageEdge,
          paddingBottom: spaceBelow,
        }}
      >
        <YStack gap="$4" pb="$4">
          <Facts>
            <Fact label="Computer">{name}</Fact>
            <Fact label="Folder" code>
              {session.directory}
            </Fact>
            <Fact label="Agent">{providerName(session.provider)}</Fact>
            <Fact label="Session">{session.title}</Fact>
            <Fact label="Tool">{approval.tool}</Fact>
          </Facts>
          {pending && away ? (
            <Notice
              title={`${name} is not connected`}
              message="The agent waits for it to be back."
            />
          ) : null}
          {pending && unknown ? (
            <YStack gap="$2">
              <Notice
                title="It is not known which computer asks"
                message="The list of computers did not load, or this one is not in it."
              />
              <Button self="flex-start" onPress={computers.refetch}>
                Look again
              </Button>
            </YStack>
          ) : null}
          <Request summary={approval.summary} />
        </YStack>
        <View {...endMarker} />
        <Button self="flex-start" onPress={() => returnToSession(session.id)}>
          Open the session
        </Button>
      </ScrollView>
      <BottomBar>
        <Swap at={pending ? 'question' : 'outcome'}>
          {pending ? (
            <DecisionBar
              approval={approval}
              decide={decide}
              ready={ready}
              blocked={blocked()}
              suggestedReason={cut ? splitRequest : ''}
            />
          ) : (
            <OutcomeBar
              approval={approval}
              session={session}
              tooLate={wasAnsweredBefore(decide.error) ? failureMessage(decide.error) : undefined}
            />
          )}
        </Swap>
      </BottomBar>
    </KeyboardFrame>
  );
}

function LoadedApproval({ approval }: { readonly approval: AgentApproval }) {
  return (
    <QueryView
      query={useSession(approval.sessionId)}
      loading="Loading where it asks…"
      failed="Could not load the session"
    >
      {(session) => <ApprovalRequest approval={approval} session={session} />}
    </QueryView>
  );
}

export function ApprovalPage({ approvalId }: { readonly approvalId: string }) {
  return (
    <View flex={1} bg="$background">
      <QueryView
        key={approvalId}
        query={useApproval(approvalId)}
        loading="Loading the request…"
        failed="Could not load the request"
      >
        {(approval) => <LoadedApproval approval={approval} />}
      </QueryView>
    </View>
  );
}

export function ApprovalScreen() {
  const { approvalId } = useLocalSearchParams<{ approvalId: string }>();
  return (
    <BesideList list="/agents" itemId={approvalId} as="request">
      <ApprovalPage approvalId={approvalId} />
    </BesideList>
  );
}
