import { plural, t } from '@lingui/core/macro';
import type { AgentProject, AgentSession } from '@tsynapse/api';
import { Bot, Merge, PenLine } from '@tamagui/lucide-icons';
import { Button, FadeIn, Group, oneLineOrTwo, Reveal, Section, Text } from '@tsynapse/ui';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { useLocalSearchParams } from 'expo-router';
import { useState, type ReactNode } from 'react';
import { RefreshControl, ScrollView } from 'react-native';
import { View, XStack, YStack } from 'tamagui';

import { columnStyle, pageEdge, spaceBelow } from '@/components/page-column';
import { revealHidden } from '@/components/plain-text';
import { BesideList } from '@/navigation/details/beside-list';
import { PageTitle } from '@/navigation/details/page-title';
import { useAwaited } from '@/queries/awaited-parts';
import { LatePart } from '@/queries/late-part';
import { ListFooter } from '@/queries/query-list';
import { loadMore } from '@/queries/load-more';
import { useTellMissing } from '@/queries/missing-parts';
import { QueryView } from '@/queries/query-view';
import { useManualRefresh } from '@/queries/use-manual-refresh';

import { ApprovalCard } from '../approvals/approval-card';
import { useWaitingApprovals } from '../approvals/approval-queries';
import { TokenDays, TokenDaysOfProject } from '../days/token-days';
import { isRunning } from '../overview/arrange-sessions';
import { PullsLink } from '../pulls/pulls-link';
import { ProjectTodos } from '../todos/project-todos';

import { ProjectComputerRows } from './project-computer-rows';
import { useProject, useProjectSessions } from './project-queries';
import { ProjectSessionRow } from './project-session-row';
import { ProjectSessionsShape } from './project-sessions-shape';
import { ProjectUsage, useProjectUsage } from './project-usage';
import { hasWorkers } from './project-words';
import { hideWords, useOrganizeProject } from './use-project-menu';

const fewOthers = 5;
const mostShapes = 12;

type SessionsProps = { readonly sessions: readonly AgentSession[]; readonly namesProgram: boolean };

function Sessions({ sessions, namesProgram }: SessionsProps) {
  return (
    <Group>
      {sessions.map((session) => (
        <ProjectSessionRow key={session.id} session={session} namesProgram={namesProgram} />
      ))}
    </Group>
  );
}

function workFirst(left: AgentSession, right: AgentSession): number {
  return (
    Number(isRunning(right)) - Number(isRunning(left)) ||
    Date.parse(right.updatedAt) - Date.parse(left.updatedAt)
  );
}

type AwaitedSessionsProps = SessionsProps & {
  readonly label: string;
  readonly awaited: number | undefined;
  readonly children?: ReactNode;
};

function AwaitedSessions({ label, awaited, children, ...props }: AwaitedSessionsProps) {
  const what = label.toLowerCase();
  return (
    <Reveal open={(awaited ?? props.sessions.length) > 0} inGap="$5">
      <Section label={label}>
        {awaited === undefined ? (
          <FadeIn>
            <Sessions {...props} />
          </FadeIn>
        ) : (
          <ProjectSessionsShape label={t`Loading ${what}…`} rows={Math.min(awaited, mostShapes)} />
        )}
        {children}
      </Section>
    </Reveal>
  );
}

type OthersProps = SessionsProps & { readonly total: number; readonly isAwaited: boolean };

function Others({ sessions, namesProgram, total, isAwaited }: OthersProps) {
  const [all, setAll] = useState(false);
  return (
    <AwaitedSessions
      label={t`Other conversations`}
      sessions={all ? sessions : sessions.slice(0, fewOthers)}
      namesProgram={namesProgram}
      awaited={isAwaited ? Math.min(total, fewOthers) : undefined}
    >
      {!all && total > fewOthers ? (
        <ShowMore more={total - fewOthers} disabled={isAwaited} onPress={() => setAll(true)} />
      ) : null}
    </AwaitedSessions>
  );
}

function Actions({ project }: { readonly project: AgentProject }) {
  const { hidden, changing, ...organizing } = useOrganizeProject(project);
  const hide = hideWords(hidden);
  return (
    <XStack gap="$2" flexWrap="wrap">
      <Button icon={PenLine} onPress={organizing.rename}>
        {t`Rename`}
      </Button>
      <Button icon={Merge} aria-haspopup="dialog" onPress={organizing.join}>
        {t`Join with another project`}
      </Button>
      <Button icon={hide.icon} disabled={changing} onPress={organizing.toggleHidden}>
        {hide.label}
      </Button>
    </XStack>
  );
}

type LoadedProjectProps = {
  readonly project: AgentProject;
  readonly onRefresh: () => Promise<unknown>;
};

function LoadedProject({ project, onRefresh }: LoadedProjectProps) {
  const query = useProjectSessions(project.id);
  useAwaited(query.isPending);
  const waiting = useWaitingApprovals();
  useTellMissing(waiting, t`requests of agents`);
  const approvals = (waiting.data ?? []).filter(({ projectId }) => projectId === project.id);
  const requests = waiting.isPending ? (project.waiting ?? 0) : approvals.length;
  const { refreshing, refresh } = useManualRefresh(() =>
    Promise.all([onRefresh(), query.refetch()]),
  );
  const usage = useProjectUsage(project);
  const sessions = [...(query.data ?? [])].sort(workFirst);
  const namesProgram = new Set(sessions.map(({ provider }) => provider)).size > 1;
  const isLed = hasWorkers(project);
  const managerId = project.manager?.id;
  const manager = sessions.find(({ id }) => id === managerId) ?? project.manager;
  const workers = sessions.filter(({ id, role }) => role === 'worker' && id !== managerId);
  const others = sessions.filter(({ id, role }) => role !== 'worker' && id !== managerId);
  return (
    <>
      <PageTitle>{revealHidden(project.name)}</PageTitle>
      <ScrollView
        testID="project"
        contentContainerStyle={{
          ...columnStyle('text'),
          paddingTop: pageEdge,
          paddingBottom: spaceBelow,
        }}
        refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
      >
        <YStack gap="$5">
          {project.repository ? (
            <YStack gap="$1">
              <Text px="$1" fontSize="$2" color="$textMuted" numberOfLines={oneLineOrTwo()}>
                {revealHidden(project.repository)}
              </Text>
              <ProjectUsage px="$1" lines={usage.inFull} inGap="$1" />
            </YStack>
          ) : (
            <ProjectUsage px="$1" lines={usage.inFull} inGap="$5" />
          )}
          <LatePart
            isHere={approvals.length > 0}
            isExpected={requests > 0}
            label={t`Needs your answer`}
            detail={plural(requests, { one: 'Show # request', other: 'Show # requests' })}
            icon={Bot}
            inGap="$5"
          >
            <Section label={t`Needs your answer`}>
              <YStack gap="$3">
                {approvals.map((approval) => (
                  <ApprovalCard key={approval.id} approval={approval} />
                ))}
              </YStack>
            </Section>
          </LatePart>
          <ProjectTodos project={project} />
          <Section label={isLed ? t`Manager` : t`Agent`}>
            {manager ? (
              <Sessions sessions={[manager]} namesProgram={namesProgram} />
            ) : (
              <Text px="$1" color="$textMuted">
                {isLed
                  ? t`None. The next agent that you start leads the project.`
                  : t`None. The next agent that you start appears here.`}
              </Text>
            )}
          </Section>
          <AwaitedSessions
            label={t`Workers`}
            sessions={workers}
            namesProgram={namesProgram}
            awaited={query.isPending ? project.workers.total : undefined}
          />
          <PullsLink project={project} />
          <Section label={t`Computers`}>
            <ProjectComputerRows computers={project.computers} />
          </Section>
          <TokenDays>
            <TokenDaysOfProject projectId={project.id} />
          </TokenDays>
          <Others
            sessions={others}
            namesProgram={namesProgram}
            total={project.others.total}
            isAwaited={query.isPending}
          />
          <ListFooter
            loading={query.isFetchingNextPage}
            failed={query.isError}
            onRetry={() => void (query.hasNextPage ? loadMore(query) : query.refetch())}
          />
          <Actions project={project} />
        </YStack>
      </ScrollView>
    </>
  );
}

export function ProjectPage({ projectId }: { readonly projectId: string }) {
  const query = useProject(projectId);
  return (
    <View key={projectId} flex={1} bg="$background">
      <QueryView
        query={query}
        loading={t`Loading the project…`}
        failed={t`Could not load the project`}
        gone={{
          title: t`This project no longer exists`,
          message: t`It was joined with another one, or its last conversation was deleted.`,
        }}
      >
        {(project) => <LoadedProject project={project} onRefresh={query.refetch} />}
      </QueryView>
    </View>
  );
}

export function ProjectScreen() {
  const { projectId } = useLocalSearchParams<{ projectId: string }>();
  return (
    <BesideList list="/agents" itemId={projectId} as="project">
      <ProjectPage projectId={projectId} />
    </BesideList>
  );
}
