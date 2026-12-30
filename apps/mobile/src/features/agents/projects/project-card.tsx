import { t } from '@lingui/core/macro';
import type { AgentProject } from '@tsynapse/api';
import { ListTodo, Users } from '@tamagui/lucide-icons';
import { Button, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { ComputerMark } from '@/features/devices/computer-mark';
import { shortTime } from '@/time/format-time';

import { openPressed, openProject } from '../open-agent';
import { isPinned } from '../overview/arrange-sessions';
import { DragSession } from '../sides/drag-session';
import { useBesideItem } from '../sides/use-beside-item';
import { SlimRow } from '../slim-row';
import { windowItems } from '../window/window-items';
import { howFar } from '../tasks/task-words';
import { leftWords } from '../todos/todo-words';
import { useComputers } from '../use-computers';

import { computersText, namedComputers } from './project-computers';
import { ProjectState, projectStateLabel } from './project-state';
import { useProjectUsage } from './project-usage';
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

type CountProps = {
  readonly icon: typeof Users;
  readonly isNew?: boolean;
  readonly children: number;
};

function Count({ icon: Icon, isNew = false, children }: CountProps) {
  return (
    <XStack items="center" gap="$1.5">
      <Icon size="$icon.small" color="$textMuted" />
      <Text
        fontSize="$1"
        color={isNew ? '$accentText' : '$textMuted'}
        fontVariant={['tabular-nums']}
      >
        {children}
      </Text>
    </XStack>
  );
}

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
  const at = computers.find(({ isAtWork }) => isAtWork) ?? computers[0];
  const isBusy = at?.isAtWork === true;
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
      <SlimRow
        name={name}
        label={label.filter(Boolean).join(', ')}
        mark={<ComputerMark id={at?.nodeId ?? ''} isAtWork={isBusy} moves={isBusy} />}
        state={<ProjectState inHeader project={project} standstill={standstill} now={now} />}
        text={doing}
        when={when}
        news={news}
        pinned={pinned}
        progress={progress}
        shown={isShown('manager')}
        menu={menu}
        end={
          <Button
            look={shown === 'project' ? 'selected' : 'ghost'}
            shrink={0}
            minW="$true"
            height="$true"
            px="$2"
            aria-label={[
              t`About the project`,
              name,
              computersText(computers),
              crewText(project),
              unseen > 0 && t`${unseen} new`,
              todos > 0 && leftWords(todos),
            ]
              .filter(Boolean)
              .join(', ')}
            {...(shown === undefined ? {} : { 'aria-current': shown === 'project' })}
            onPress={() => openProject(project.id)}
          >
            <YStack>
              <Count icon={Users} isNew={unseen > 0}>
                {project.workers.total + project.others.total}
              </Count>
              {todos > 0 ? <Count icon={ListTodo}>{todos}</Count> : null}
            </YStack>
          </Button>
        }
        onPress={(event) => (manager ? openPressed(event, manager.id) : openProject(project.id))}
      />
    </DragSession>
  );
}
