import { t } from '@lingui/core/macro';
import type { AgentProject } from '@tsynapse/api';

import { revealHidden } from '@/components/plain-text';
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

import { computersText, namedComputers, ProjectPlaces } from './project-computers';
import { projectStateOf } from './project-state';
import { useProjectUsage } from './project-usage';
import { agentsIn, crewText, withoutMarks } from './project-words';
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
  const state = projectStateOf({ project, standstill, now });
  const unseen = project.others.unseen ?? 0;
  const { inShort: usage } = useProjectUsage(project);
  const inTotal = usage.join(', ');
  const label = [
    name,
    state.label,
    waiting > 0 && t`${waiting} waiting for you`,
    computersText(computers),
    crewText(project),
    unseen > 0 && t`${unseen} new`,
    todos > 0 && leftWords(todos),
    progress,
    usage.length > 0 && t`takes ${inTotal}`,
    when,
    news && t`new`,
    pinned && t`pinned`,
  ];
  return (
    <DragSession sessionId={manager?.id}>
      <SlimRow
        name={name}
        label={label.filter(Boolean).join(', ')}
        state={state}
        text={standstill ?? (doing || state.label)}
        when={when}
        news={news}
        pinned={pinned}
        progress={progress}
        shown={shown === undefined ? undefined : shown !== 'none'}
        menu={menu}
        below={<ProjectPlaces computers={computers} agents={agentsIn(project)} />}
        onPress={(event) => (manager ? openPressed(event, manager.id) : openProject(project.id))}
      />
    </DragSession>
  );
}
