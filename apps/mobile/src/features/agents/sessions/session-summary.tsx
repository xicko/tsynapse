import { Button, Reveal } from '@tsynapse/ui';
import type { AgentSession } from '@tsynapse/api';
import { ChevronDown, ChevronUp, FileDiff } from '@tamagui/lucide-icons';
import { useState } from 'react';
import { Text, XStack, YStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';
import { fullTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { ChangedFiles } from '../changes/changed-files';
import { Fact, Facts } from '../facts';
import { folderName, policyInShort, providerName } from '../names';
import { openChanges } from '../open-agent';
import { effortOf, modelOf } from '../running-model';
import { SessionState, stateLabel } from '../session-state';
import { useDeviceName } from '../use-computers';
import { useSessionProvider } from '../use-providers';
import { RemoveWorktree, WorktreeFacts } from '../worktrees/worktree-details';

import { EndAgent } from './end-agent';
import { SessionActions } from './session-actions';

type SessionSummaryProps = {
  readonly session: AgentSession;
  readonly computer: string;
  readonly standstill: string | undefined;
  readonly now: number;
};

function Details({ session, computer }: Omit<SessionSummaryProps, 'standstill' | 'now'>) {
  const device = useDeviceName(session.createdBy);
  const now = useNow();
  const model = modelOf(session, useSessionProvider(session));
  const agent = [providerName(session.provider), model, effortOf(session)]
    .filter(Boolean)
    .join(', ');
  return (
    <YStack px="$4" pb="$3">
      <Facts>
        <Fact label="Computer">{computer}</Fact>
        <Fact label="Folder" code>
          {session.directory}
        </Fact>
        <WorktreeFacts session={session} />
        <Fact label="Agent">{`${agent}, ${policyInShort(session.approvalPolicy)}`}</Fact>
        {session.planning ? (
          <Fact label="Plan">Changes nothing before you approve its plan</Fact>
        ) : null}
        <Fact label="Started">{`${fullTime(session.createdAt, now)} from ${device}`}</Fact>
        <ChangedFiles session={session} />
      </Facts>
      <EndAgent session={session} computer={computer} />
      <RemoveWorktree session={session} />
      <SessionActions session={session} />
    </YStack>
  );
}

export function SessionSummary({ session, computer, standstill, now }: SessionSummaryProps) {
  const [open, setOpen] = useState(false);
  const Chevron = open ? ChevronUp : ChevronDown;
  const place = `${computer} · ${folderName(session.directory)}`;
  const action = open ? 'Hide the details' : 'Show the details';
  return (
    <YStack borderBottomWidth={1} borderColor="$borderColor">
      <PageColumn kind="text" px={0}>
        <XStack items="center" pr="$2">
          <Button
            look="ghost"
            flex={1}
            minW={0}
            height="auto"
            minH={44}
            px="$4"
            justify="flex-start"
            aria-label={`${action}. ${stateLabel({ session, standstill, now })}, ${place}`}
            aria-expanded={open}
            onPress={() => setOpen(!open)}
          >
            <XStack flex={1} minW={0} items="center" gap="$3">
              <SessionState session={session} standstill={standstill} now={now} />
              <Text
                flex={1}
                minW={0}
                text="left"
                fontSize="$2"
                color="$textMuted"
                numberOfLines={1}
              >
                {place}
              </Text>
              <Chevron size={18} />
            </XStack>
          </Button>
          <Button
            look="ghost"
            aria-label="Show what changed"
            width={44}
            height={44}
            p={0}
            icon={<FileDiff size={18} />}
            onPress={() => openChanges(session.id)}
          />
        </XStack>
        <Reveal open={open}>
          <Details session={session} computer={computer} />
        </Reveal>
      </PageColumn>
    </YStack>
  );
}
