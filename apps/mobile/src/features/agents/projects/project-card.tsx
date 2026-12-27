import { t } from '@lingui/core/macro';
import type { AgentProject } from '@tsynapse/api';
import { ChevronRight, ListTodo, Pin } from '@tamagui/lucide-icons';
import { Badge, Group, RowButton, Text } from '@tsynapse/ui';
import { View, XStack, YStack } from 'tamagui';

import { shortTime } from '@/time/format-time';

import { openPressed, openProject } from '../open-agent';
import { isPinned } from '../overview/arrange-sessions';
import { DragSession } from '../sides/drag-session';
import { useBesideItem } from '../sides/use-beside-item';
import { windowItems } from '../window/window-items';
import { howFar } from '../tasks/task-words';
import { revealHidden } from '../text/plain-text';
import { leftWords } from '../todos/todo-words';
import { useComputers } from '../use-computers';

import { computersText, namedComputers, ProjectComputers } from './project-computers';
import { ProjectState, projectStateLabel } from './project-state';
import { ProjectUsage, useProjectUsage } from './project-usage';
import { crewText, withoutMarks } from './project-words';
import { useProjectMenu } from './use-project-menu';

const promptPreview = 300;

type ProjectCardProps = {
  readonly project: AgentProject;
  readonly standstill: string | undefined;
  readonly news: boolean;
  readonly now: number;
  readonly shown?: 'manager' | 'project' | 'none' | undefined;
};

function doingOf({ manager, saying }: AgentProject): string {
  if (saying) return withoutMarks(saying);
  return manager ? revealHidden(manager.prompt.slice(0, promptPreview).trim()) : '';
}

export function ProjectCard({ project, standstill, news, now, shown }: ProjectCardProps) {
  const { manager, waiting = 0, todos = 0 } = project;
  const name = revealHidden(project.name);
  const computers = namedComputers(project.computers, useComputers());
  const beside = useBesideItem(manager?.id, shown === 'manager');
  const menu = [...beside, ...windowItems(manager?.id), ...useProjectMenu(project)];
  const pinned = manager !== undefined && isPinned(manager);
  const progress = manager?.tasks && howFar(manager.tasks);
  const when = shortTime(project.updatedAt, now);
  const doing = doingOf(project);
  const crew = crewText(project);
  const unseen = project.others.unseen ?? 0;
  const { inShort: usage } = useProjectUsage(project);
  const inTotal = usage.join(', ');
  const label = [
    name,
    projectStateLabel({ project, standstill, now }),
    waiting > 0 && t`${waiting} waiting for you`,
    progress,
    usage.length > 0 && t`takes ${inTotal}`,
    when,
    news && t`new`,
    pinned && t`pinned`,
  ];
  const isShown = (part: 'manager' | 'project') =>
    shown === undefined ? undefined : shown === part;
  return (
    <DragSession sessionId={manager?.id}>
      <Group>
        <RowButton
          title={name}
          label={label.filter(Boolean).join(', ')}
          shown={isShown('manager')}
          actions={menu}
          onPress={(event) => (manager ? openPressed(event, manager.id) : openProject(project.id))}
        >
          <YStack flex={1} minW={0} gap="$2" py="$1">
            <XStack justify="space-between" items="center" gap="$3">
              <ProjectState project={project} standstill={standstill} now={now} />
              <XStack items="center" gap="$2" shrink={1}>
                {news ? <Badge tone="accent">{t`New`}</Badge> : null}
                {pinned ? <Pin size="$icon.small" color="$textMuted" /> : null}
                {progress ? (
                  <Text fontSize="$2" color="$textMuted" numberOfLines={1}>
                    {progress}
                  </Text>
                ) : null}
                <Text shrink={0} fontSize="$2" color="$textMuted">
                  {when}
                </Text>
              </XStack>
            </XStack>
            <Text text="left" fontSize="$5" fontWeight="600" numberOfLines={2}>
              {name}
            </Text>
            {doing ? (
              <Text text="left" fontSize="$2" color="$textMuted" numberOfLines={2}>
                {doing}
              </Text>
            ) : null}
            <ProjectUsage lines={usage} inGap="$2" />
          </YStack>
        </RowButton>
        <RowButton
          title={name}
          label={[
            t`About the project`,
            name,
            computersText(computers),
            crew,
            todos > 0 && leftWords(todos),
          ]
            .filter(Boolean)
            .join(', ')}
          shown={isShown('project')}
          onPress={() => openProject(project.id)}
        >
          <XStack flex={1} minW={0} minH="$6" items="center" gap="$3">
            <ProjectComputers computers={computers} />
            {unseen > 0 ? <Badge tone="accent">{t`${unseen} new`}</Badge> : null}
            {todos > 0 ? (
              <XStack shrink={0} items="center" gap="$1">
                <ListTodo size="$icon.small" color="$textMuted" />
                <Text fontSize="$2" color="$textMuted" fontVariant={['tabular-nums']}>
                  {todos}
                </Text>
              </XStack>
            ) : null}
            {crew ? (
              <Text shrink={0} fontSize="$2" color="$textMuted">
                {crew}
              </Text>
            ) : null}
            <View shrink={0}>
              <ChevronRight size="$icon.standard" color="$textFaint" />
            </View>
          </XStack>
        </RowButton>
      </Group>
    </DragSession>
  );
}
