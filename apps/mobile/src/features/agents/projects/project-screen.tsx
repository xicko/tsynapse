import type { AgentProject, AgentSession } from '@tsynapse/api';
import { Bot, Merge, PenLine } from '@tamagui/lucide-icons';
import { Button, EmptyState, FadeIn, Group, Section } from '@tsynapse/ui';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { RefreshControl, ScrollView } from 'react-native';
import { Text, View, XStack, YStack } from 'tamagui';

import { columnStyle, pageEdge, spaceBelow } from '@/components/page-column';
import { isMissing } from '@/hub/is-missing';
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
import { revealHidden } from '../text/plain-text';
import { ProjectTodos } from '../todos/project-todos';

import { ProjectComputerRows } from './project-computer-rows';
import { useProject, useProjectSessions } from './project-queries';
import { ProjectSessionRow } from './project-session-row';
import { ProjectUsage, useProjectUsage } from './project-usage';
import { countOf } from './project-words';
import { hideWords, useOrganizeProject } from './use-project-menu';

const fewOthers = 5;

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

type OthersProps = SessionsProps & { readonly total: number };

function Others({ sessions, namesProgram, total }: OthersProps) {
  const [all, setAll] = useState(false);
  const shown = all ? sessions : sessions.slice(0, fewOthers);
  return (
    <Section label="Other conversations">
      <Sessions sessions={shown} namesProgram={namesProgram} />
      {!all && total > fewOthers ? (
        <ShowMore more={total - fewOthers} onPress={() => setAll(true)} />
      ) : null}
    </Section>
  );
}

function Actions({ project }: { readonly project: AgentProject }) {
  const { hidden, changing, ...organizing } = useOrganizeProject(project);
  const hide = hideWords(hidden);
  return (
    <XStack gap="$2" flexWrap="wrap">
      <Button icon={PenLine} onPress={organizing.rename}>
        Rename
      </Button>
      <Button icon={Merge} aria-haspopup="dialog" onPress={organizing.join}>
        Join with another project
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
  useTellMissing(waiting, 'requests of agents');
  const approvals = (waiting.data ?? []).filter(({ projectId }) => projectId === project.id);
  const { refreshing, refresh } = useManualRefresh(() =>
    Promise.all([onRefresh(), query.refetch()]),
  );
  const usage = useProjectUsage(project);
  const sessions = [...(query.data ?? [])].sort(workFirst);
  const namesProgram = new Set(sessions.map(({ provider }) => provider)).size > 1;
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
              <Text px="$1" fontSize="$2" color="$textMuted" numberOfLines={1}>
                {revealHidden(project.repository)}
              </Text>
              <ProjectUsage px="$1" lines={usage.inFull} inGap="$1" />
            </YStack>
          ) : (
            <ProjectUsage px="$1" lines={usage.inFull} inGap="$5" />
          )}
          <LatePart
            isHere={approvals.length > 0}
            label="Needs your answer"
            detail={`Show ${countOf(approvals.length, 'request')}`}
            icon={Bot}
            inGap="$5"
          >
            <Section label="Needs your answer">
              <YStack gap="$3">
                {approvals.map((approval) => (
                  <ApprovalCard key={approval.id} approval={approval} />
                ))}
              </YStack>
            </Section>
          </LatePart>
          <ProjectTodos projectId={project.id} />
          <Section label="Manager">
            {manager ? (
              <Sessions sessions={[manager]} namesProgram={namesProgram} />
            ) : (
              <Text px="$1" color="$textMuted">
                All its conversations are in the archive. Start an agent, and it leads the project.
              </Text>
            )}
          </Section>
          {workers.length > 0 ? (
            <Section label="Workers">
              <Sessions sessions={workers} namesProgram={namesProgram} />
            </Section>
          ) : null}
          <PullsLink project={project} />
          <Section label="Computers">
            <ProjectComputerRows computers={project.computers} />
          </Section>
          <TokenDays>
            <TokenDaysOfProject projectId={project.id} />
          </TokenDays>
          {others.length > 0 ? (
            <FadeIn>
              <Others sessions={others} namesProgram={namesProgram} total={project.others.total} />
            </FadeIn>
          ) : null}
          <ListFooter
            loading={query.isFetchingNextPage || query.isPending}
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
  if (isMissing(query.error)) {
    return (
      <EmptyState
        title="This project is gone"
        message="It was joined with another one, or its last conversation was deleted."
      />
    );
  }
  return (
    <View key={projectId} flex={1} bg="$background">
      <QueryView query={query} loading="Loading the project…" failed="Could not load the project">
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
