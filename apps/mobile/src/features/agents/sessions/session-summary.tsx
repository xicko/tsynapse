import { IconButton, Reveal, Text } from '@tsynapse/ui';
import { Line } from '@tsynapse/ui/show/line';
import { FoldHead } from '@tsynapse/ui/show/fold';
import type { AgentSession } from '@tsynapse/api';
import { ScreenShare } from '@tamagui/lucide-icons';
import { useState } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { Fact, Facts } from '@/components/facts';
import { GivingWay } from '@/components/giving-way';
import { PageColumn } from '@/components/page-column';
import { useWaysToScreens } from '@/features/devices/remote-desktop';
import { wayToScreen } from '@/features/devices/way-to-screen';
import { fullTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { BesideButtons } from '../beside/beside-buttons';
import { ChangedFiles } from '../changes/changed-files';
import { ComputerButtons } from '../computers/computer-card';
import { useNamedDevice } from '../computers/named-device';
import { FolderFact } from '../folder-fact';
import { LinkedSessions } from '../forks/fork-links';
import { LoadFact } from '../load/load-fact';
import { insteadOfAuto, workplaceName } from '../names';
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
  if (begunBy === 'rule') return 'by a rule';
  if (begunBy === 'repair') return 'by itself, to repair a pull request';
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
        <Fact label="Computer" icon="computer">
          {computer}
        </Fact>
        <FolderFact session={session} />
        <WorktreeFacts session={session} />
        <Fact label="Agent" icon="agents">
          {agent}
        </Fact>
        {instead ? (
          <Fact label="Now" icon="rights">
            {instead}
          </Fact>
        ) : null}
        {session.planning ? (
          <Fact label="Plan" icon="plan">
            Changes nothing before you approve its plan
          </Fact>
        ) : null}
        <Fact label="Started" icon="since">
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
    <IconButton
      label={
        screen.wakes
          ? `Wake ${device.displayName} and open its screen`
          : `Open the screen of ${device.displayName}`
      }
      icon={ScreenShare}
      iconSize="$icon.standard"
      disabled={screen.blocked !== undefined}
      onPress={screen.open}
    />
  );
}

export function SessionSummary({ session, computer, standstill, now }: SessionSummaryProps) {
  const [open, setOpen] = useState(false);
  const place = `${computer} · ${workplaceName(session)}`;
  const action = open ? 'Hide the details' : 'Show the details';
  return (
    <>
      <PageColumn kind="text" px={0}>
        <XStack items="center" px="$2">
          <View flex={1} minW={0}>
            <FoldHead
              dense
              open={open}
              name={`${action}. ${stateLabel({ session, standstill, now })}, ${place}`}
              onToggle={setOpen}
            >
              <XStack items="center" gap="$3">
                <SessionState session={session} standstill={standstill} now={now} />
                <Text flex={1} minW={0} fontSize="$2" color="$textMuted" numberOfLines={1}>
                  {place}
                </Text>
              </XStack>
            </FoldHead>
          </View>
          <ScreenButton nodeId={session.nodeId} />
          {session.question ? null : <BesideButtons session={session} />}
        </XStack>
      </PageColumn>
      <GivingWay>
        <Reveal open={open}>
          <PageColumn kind="text" px={0}>
            <Details session={session} computer={computer} />
          </PageColumn>
        </Reveal>
      </GivingWay>
      <Line />
    </>
  );
}
