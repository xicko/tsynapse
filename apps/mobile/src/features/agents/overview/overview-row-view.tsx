import { scale } from '@tsynapse/ui';
import type { ReactElement } from 'react';
import { Text, View, XStack, YStack } from 'tamagui';

import type { ShownItem } from '@/navigation/details/shown-item';

import { ApprovalCard } from '../approvals/approval-card';
import { OnComputers } from '../conversations/on-computers';
import { ProjectCard } from '../projects/project-card';
import { isLoneSession } from '../projects/project-words';
import { QuestionsCard } from '../questions/questions-card';
import { useComputers } from '../use-computers';
import { useStandstill } from '../use-standstill';

import type { ListedProject } from './arrange-projects';
import { CardRow } from './card-row';
import { ListedSession } from './listed-session';
import type { OverviewRow } from './overview-rows';
import { SessionCard } from './session-card';
import { TmuxAgentCard } from './tmux-agent-card';

const gap = scale.space[3];

type CardRowProps = { readonly columns: number; readonly children: readonly ReactElement[] };

function CardRow({ columns, children }: CardRowProps) {
  return (
    <XStack gap={gap}>
      {Array.from({ length: columns }, (_, column) => (
        <View key={children[column]?.key ?? column} grow={1} shrink={1} flexBasis={0} minW={0}>
          {children[column]}
        </View>
      ))}
    </XStack>
  );
}

export type RowProps = {
  readonly row: OverviewRow;
  readonly columns: number;
  readonly now: number;
  readonly requests: ShownItem;
  readonly sessions: ShownItem;
  readonly projects: ShownItem;
  readonly conversations: ShownItem;
};

type ProjectInListProps = Pick<RowProps, 'now' | 'sessions' | 'projects'> & ListedProject;

function ProjectInList({ project, news, now, sessions, projects }: ProjectInListProps) {
  const computers = useComputers();
  const { standstillOf } = useStandstill();
  const { manager } = project;
  const standstill = manager && standstillOf(manager, now);
  if (manager && isLoneSession(project)) {
    return (
      <SessionCard
        session={manager}
        computer={computers.nameOf(manager.nodeId)}
        standstill={standstill}
        news={news}
        now={now}
        shown={sessions.isShown(manager.id)}
      />
    );
  }
  const isShown = projects.isShown(project.id);
  const part = isShown ? 'project' : manager && sessions.isShown(manager.id) ? 'manager' : 'none';
  return (
    <ProjectCard
      project={project}
      standstill={standstill}
      news={news}
      now={now}
      shown={isShown === undefined ? undefined : part}
    />
  );
}

export function OverviewRowView({
  row,
  columns,
  now,
  requests,
  sessions,
  projects,
  conversations,
}: RowProps) {
  const computers = useComputers();
  if (row.kind === 'heading') {
    return (
      <YStack px="$1" mt="$2" gap="$1">
        <Text role="heading" fontSize="$2" fontWeight="600" color="$textMuted">
          {row.title}
        </Text>
        {row.note ? (
          <Text fontSize="$2" color="$textMuted">
            {row.note}
          </Text>
        ) : null}
      </YStack>
    );
  }
  if (row.kind === 'more') {
    return (
      <Button look="outline" self="flex-start" onPress={row.show}>
        {row.title}
      </Button>
    );
  }
  if (row.kind === 'computers') {
    const { hosts, words } = row;
    return <OnComputers {...{ hosts, words, columns, now, conversations }} />;
  }
  if (row.kind === 'questions') return <QuestionsCard sessions={sessions} now={now} />;
  if (row.kind === 'found') {
    return (
      <CardRow columns={columns}>
        {row.items.map(({ session, excerpt }) => (
          <ListedSession
            key={session.id}
            session={session}
            shown={sessions.isShown(session.id)}
            excerpt={excerpt}
          />
        ))}
      </CardRow>
    );
  }
  if (row.kind === 'tmux') {
    return (
      <CardRow columns={columns}>
        {row.items.map((item) => (
          <TmuxAgentCard
            key={item.key}
            item={item}
            computer={computers.nameOf(item.session.nodeId)}
            now={now}
          />
        ))}
      </CardRow>
    );
  }
  return (
    <CardRow columns={columns}>
      {row.kind === 'approvals'
        ? row.items.map((approval) => (
            <ApprovalCard
              key={approval.id}
              approval={approval}
              shown={requests.isShown(approval.id)}
            />
          ))
        : row.items.map((item) => (
            <ProjectInList
              key={item.project.id}
              {...item}
              now={now}
              sessions={sessions}
              projects={projects}
            />
          ))}
    </CardRow>
  );
}
