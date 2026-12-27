import { t } from '@lingui/core/macro';
import type { AgentProject } from '@tsynapse/api';

import { SessionState, StateLine, stateLabel } from '../session-state';

import { workingText } from './project-words';

type ProjectStateProps = {
  readonly project: AgentProject;
  readonly standstill: string | undefined;
  readonly now: number;
};

function crewAtWork({ manager, ...crew }: AgentProject): string | undefined {
  const rests = !manager || manager.state === 'stopped' || manager.state === 'idle';
  return rests && !manager?.unanswered && !manager?.continues ? workingText(crew) : undefined;
}

export function projectStateLabel({ project, standstill, now }: ProjectStateProps): string {
  const working = crewAtWork(project);
  if (working) return working;
  return project.manager
    ? stateLabel({ session: project.manager, standstill, now })
    : t`No manager`;
}

export function ProjectState({ project, standstill, now }: ProjectStateProps) {
  const working = crewAtWork(project);
  if (working) return <StateLine label={working} color="$infoText" />;
  if (!project.manager) return <StateLine label={t`No manager`} color="$textMuted" />;
  return <SessionState session={project.manager} standstill={standstill} now={now} />;
}
