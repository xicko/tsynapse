import { t } from '@lingui/core/macro';
import { growthOfLetters, IconButton, Reveal, scale, Text } from '@tsynapse/ui';
import { Line } from '@tsynapse/ui/show/line';
import { FoldHead } from '@tsynapse/ui/show/fold';
import type { AgentSession } from '@tsynapse/api';
import { ScreenShare } from '@tamagui/lucide-icons';
import { use, useState } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { Fact, Facts } from '@/components/facts';
import { GivingWay } from '@/components/giving-way';
import { PageColumn } from '@/components/page-column';
import { useWaysToScreens } from '@/features/devices/remote-desktop';
import { wayToScreen } from '@/features/devices/way-to-screen';
import { fullTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { ArtifactsHere } from '../artifacts/artifacts-here';
import { allowanceUsed } from '../allowance/allowance-words';
import { BesideButtons } from '../beside/beside-buttons';
import { ChangedFiles } from '../changes/changed-files';
import { ComputerButtons } from '../computers/computer-card';
import { useNamedDevice } from '../computers/named-device';
import { FolderFact } from '../folder-fact';
import { LinkedSessions } from '../forks/fork-links';
import { LoadFact } from '../load/load-fact';
import { SessionGoal } from '../goal/session-goal';
import { insteadOfAuto, workplaceName } from '../names';
import { ProjectLine } from '../projects/project-line';
import { InTheDetails, useHoldsHead, useIsHeadFolded } from '../room/room-to-read';
import { agentWords } from '../running-model';
import { SessionState, stateLabel } from '../session-state';
import { ShownChoice } from '../shown/shown-choice';
import { RunningSites } from '../sites/running-sites';
import { SessionLoops } from '../loops/session-loops';
import { SessionTasks } from '../tasks/session-tasks';
import { howFar } from '../tasks/task-words';
import { TokensFact } from '../tokens/tokens-fact';
import { useDeviceName } from '../use-computers';
import { useSessionProvider } from '../use-providers';
import { RemoveWorktree, WorktreeFacts } from '../worktrees/worktree-details';

import { EndAgent } from './end-agent';
import { SessionHead, useIsHeadInHeader } from './session-head';
import { SessionActions } from './session-actions';

const roomForThePlace = 1.5;

type SessionSummaryProps = {
  readonly session: AgentSession;
  readonly computer: string;
  readonly standstill: string | undefined;
  readonly now: number;
};

function beginningOf({ begunBy }: AgentSession, device: string): string {
  if (begunBy === 'manager') return t`by the manager of its project`;
  if (begunBy === 'rule') return t`by a rule`;
  if (begunBy === 'repair') return t`by itself, to repair a pull request`;
  return begunBy === 'schedule' ? t`at its time, planned from ${device}` : t`from ${device}`;
}

function Details({ session, computer }: Omit<SessionSummaryProps, 'standstill' | 'now'>) {
  const device = useDeviceName(session.createdBy);
  const there = useNamedDevice(session.nodeId);
  const now = useNow();
  const agent = agentWords(session, useSessionProvider(session));
  const instead = insteadOfAuto(session);
  return (
    <YStack px="$4" pb="$3">
      <ShownChoice />
      <Facts>
        <Fact label={t`Computer`} icon="computer">
          {computer}
        </Fact>
        <FolderFact session={session} />
        <WorktreeFacts session={session} />
        <Fact label={t`Agent`} icon="agents">
          {agent}
        </Fact>
        {instead ? (
          <Fact label={t`Now`} icon="rights">
            {instead}
          </Fact>
        ) : null}
        {session.planning ? (
          <Fact label={t`Plan`} icon="plan">
            {t`Changes nothing before you approve its plan`}
          </Fact>
        ) : null}
        <Fact label={t`Started`} icon="since">
          {`${fullTime(session.createdAt, now)} ${beginningOf(session, device)}`}
        </Fact>
        <LoadFact session={session} />
        <TokensFact tokens={session.tokens} />
        <Fact label={t`Allowance`} icon="limits">
          {allowanceUsed(session)}
        </Fact>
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
          ? t`Wake ${{ computer: device.displayName }} and open its screen`
          : t`Open the screen of ${{ computer: device.displayName }}`
      }
      icon={ScreenShare}
      iconSize="$icon.standard"
      disabled={screen.blocked !== undefined}
      onPress={screen.open}
    />
  );
}

type FoldedPartsProps = Pick<SessionSummaryProps, 'session' | 'computer'>;

function FoldedParts({ session, computer }: FoldedPartsProps) {
  return (
    <InTheDetails>
      <ProjectLine session={session} />
      <SessionGoal session={session} />
      <SessionLoops session={session} />
      <SessionTasks
        inDetails
        tasks={session.tasks}
        rests={session.state !== 'working' || session.continues !== undefined}
      />
      <PageColumn kind="text" px="$4" py="$2">
        <RunningSites session={session} computer={computer} />
      </PageColumn>
    </InTheDetails>
  );
}

export function SessionSummary({ session, computer, standstill, now }: SessionSummaryProps) {
  const [open, setOpen] = useState(false);
  const isFolded = useIsHeadFolded();
  const isInHeader = useIsHeadInHeader();
  const artifacts = use(ArtifactsHere);
  useHoldsHead('details', open);
  const place = `${computer} · ${workplaceName(session)}`;
  const action = open ? t`Hide the details` : t`Show the details`;
  const state = stateLabel({ session, standstill, now });
  const tasks = isFolded && session.tasks ? howFar(session.tasks) : undefined;
  const name = [`${action}. ${state}`, place, tasks].filter(Boolean).join(', ');
  const toggleInHeader = () => {
    artifacts?.show(false);
    setOpen(!open || artifacts?.isShown === true);
  };
  return (
    <>
      <SessionHead
        session={session}
        label={name}
        state={<SessionState inHeader session={session} standstill={standstill} now={now} />}
        place={place}
        open={open}
        onToggle={toggleInHeader}
      />
      {isInHeader ? null : (
        <PageColumn kind="text" px={0}>
          <XStack items="center" px="$2">
            <View flex={1} minW={0}>
              <FoldHead dense open={open} name={name} onToggle={setOpen}>
                <XStack items="center" gap="$3">
                  <SessionState session={session} standstill={standstill} now={now} />
                  {growthOfLetters() > roomForThePlace ? null : (
                    <Text flex={1} minW={0} fontSize="$2" color="$textMuted" numberOfLines={1}>
                      {place}
                    </Text>
                  )}
                </XStack>
              </FoldHead>
            </View>
            <ScreenButton nodeId={session.nodeId} />
            {session.question ? null : <BesideButtons session={session} />}
          </XStack>
        </PageColumn>
      )}
      <GivingWay when="late" least={scale.size.true}>
        <Reveal open={open}>
          <PageColumn kind="text" px={0}>
            {isFolded ? <FoldedParts session={session} computer={computer} /> : null}
            <Details session={session} computer={computer} />
          </PageColumn>
        </Reveal>
      </GivingWay>
      {isInHeader && !open ? null : <Line />}
    </>
  );
}
