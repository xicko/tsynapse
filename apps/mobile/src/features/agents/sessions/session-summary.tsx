import { Button, Reveal } from '@tsynapse/ui';
import type { AgentSession } from '@tsynapse/api';
import { ChevronDown, ChevronUp, FileDiff } from '@tamagui/lucide-icons';
import { useState } from 'react';
import { Text, View, XStack, YStack } from 'tamagui';

import { GivingWay } from '@/components/giving-way';
import { PageColumn } from '@/components/page-column';
import { fullTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { ChangedFiles } from '../changes/changed-files';
import { Fact, Facts } from '../facts';
import { folderName, insteadOfAuto, policyInShort, providerName } from '../names';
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
  const instead = insteadOfAuto(session);
  return (
    <YStack px="$4" pb="$3">
      <Facts>
        <Fact label="Computer">{computer}</Fact>
        <Fact label="Folder" code>
          {session.directory}
        </Fact>
        <WorktreeFacts session={session} />
        <Fact label="Agent">{`${agent}, ${policyInShort(session.approvalPolicy)}`}</Fact>
        {instead ? <Fact label="Now">{instead}</Fact> : null}
        {session.planning ? (
          <Fact label="Plan">Changes nothing before you approve its plan</Fact>
        ) : null}
        <Fact label="Started">
          {session.begunBy === 'schedule'
            ? `${fullTime(session.createdAt, now)} at its time, planned from ${device}`
            : `${fullTime(session.createdAt, now)} from ${device}`}
        </Fact>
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
    <>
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
                grow={1}
                shrink={1}
                flexBasis={0}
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
      </PageColumn>
      <GivingWay>
        <Reveal open={open}>
          <PageColumn kind="text" px={0}>
            <Details session={session} computer={computer} />
          </PageColumn>
        </Reveal>
      </GivingWay>
      <View height={1} bg="$borderColor" />
    </>
  );
}
