import { t } from '@lingui/core/macro';
import type { AgentProject } from '@tsynapse/api';

import { type ShownState, stateOf } from '../session-state';

import { hasWorkers, workingText } from './project-words';

type Asked = {
  readonly project: AgentProject;
  readonly standstill: string | undefined;
  readonly now: number;
};

function crewAtWork({ manager, ...crew }: AgentProject): string | undefined {
  const rests = !manager || manager.state === 'stopped' || manager.state === 'idle';
  return rests && !manager?.unanswered && !manager?.continues ? workingText(crew) : undefined;
}

export function projectStateOf({ project, standstill, now }: Asked): ShownState {
  const working = crewAtWork(project);
  if (working) return { label: working, color: '$infoText' };
  if (project.manager) return stateOf({ session: project.manager, standstill, now });
  return { label: hasWorkers(project) ? t`No manager` : t`No agents`, color: '$textMuted' };
}
