import { Button, Reveal } from '@tsynapse/ui';
import type { AgentSession } from '@tsynapse/api';
import { ChevronDown, ChevronUp, FileDiff, ScreenShare } from '@tamagui/lucide-icons';
import { useState } from 'react';
import { Text, View, XStack, YStack } from 'tamagui';

import { GivingWay } from '@/components/giving-way';
import { PageColumn } from '@/components/page-column';
import { useWaysToScreens } from '@/features/devices/remote-desktop';
import { wayToScreen } from '@/features/devices/show-controls';
import { fullTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { ChangedFiles } from '../changes/changed-files';
import { ComputerButtons } from '../computers/computer-card';
import { useNamedDevice } from '../computers/named-device';
import { Fact, Facts } from '../facts';
import { FolderFact } from '../folder-fact';
import { LinkedSessions } from '../forks/fork-links';
import { LoadFact } from '../load/load-fact';
import { insteadOfAuto, workplaceName } from '../names';
import { openChanges } from '../open-agent';
import { agentWords } from '../running-model';
import { SessionState, stateLabel } from '../session-state';
import { TokensFact } from '../tokens/tokens-fact';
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

function beginningOf({ begunBy }: AgentSession, device: string): string {
  if (begunBy === 'manager') return 'by the manager of its project';
  return begunBy === 'schedule' ? `at its time, planned from ${device}` : `from ${device}`;
}

function Details({ session, computer }: Omit<SessionSummaryProps, 'standstill' | 'now'>) {
  const device = useDeviceName(session.createdBy);
  const there = useNamedDevice(session.nodeId);
  const now = useNow();
  const agent = agentWords(session, useSessionProvider(session));
  const instead = insteadOfAuto(session);
  return (
    <YStack px="$4" pb="$3">
      <Facts>
        <Fact label="Computer">{computer}</Fact>
        <FolderFact session={session} />
        <WorktreeFacts session={session} />
        <Fact label="Agent">{agent}</Fact>
        {instead ? <Fact label="Now">{instead}</Fact> : null}
        {session.planning ? (
          <Fact label="Plan">Changes nothing before you approve its plan</Fact>
        ) : null}
        <Fact label="Started">
          {`${fullTime(session.createdAt, now)} ${beginningOf(session, device)}`}
        </Fact>
        <LoadFact session={session} />
        <TokensFact tokens={session.tokens} />
        {session.question ? null : <ChangedFiles session={session} />}
      </Facts>
      <LinkedSessions session={session} />
      {there ? (
        <View pt="$2">
          <ComputerButtons
            device={there}
            {...(session.question ? {} : { directory: session.directory })}
          />
        </View>
      ) : null}
      <EndAgent session={session} computer={computer} />
      <RemoveWorktree session={session} />
      <SessionActions session={session} />
    </YStack>
  );
}

function ScreenButton({ nodeId }: { readonly nodeId: string }) {
  const device = useNamedDevice(nodeId);
  const ways = useWaysToScreens();
  const screen = device && wayToScreen(device, ways);
  if (!device || !screen) return null;
  return (
    <Button
      look="ghost"
      aria-label={
        screen.wakes
          ? `Wake ${device.displayName} and open its screen`
          : `Open the screen of ${device.displayName}`
      }
      width={44}
      height={44}
      p={0}
      icon={<ScreenShare size={18} />}
      disabled={screen.blocked !== undefined}
      onPress={screen.open}
    />
  );
}

export function SessionSummary({ session, computer, standstill, now }: SessionSummaryProps) {
  const [open, setOpen] = useState(false);
  const Chevron = open ? ChevronUp : ChevronDown;
  const place = `${computer} · ${workplaceName(session)}`;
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
          <ScreenButton nodeId={session.nodeId} />
          {session.question ? null : (
            <Button
              look="ghost"
              aria-label="Show what changed"
              width={44}
              height={44}
              p={0}
              icon={<FileDiff size={18} />}
              onPress={() => openChanges(session.id)}
            />
          )}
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
