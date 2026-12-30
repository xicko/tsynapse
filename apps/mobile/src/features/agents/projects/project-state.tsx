import { t } from '@lingui/core/macro';
import type { AgentProject } from '@tsynapse/api';

import { callsYou, SessionState, StateLine, stateLabel } from '../session-state';

import { hasWorkers, workingText } from './project-words';

type ProjectStateProps = {
  readonly project: AgentProject;
  readonly standstill: string | undefined;
  readonly now: number;
  readonly inHeader?: boolean;
  readonly plain?: boolean;
};

function crewAtWork({ manager, ...crew }: AgentProject): string | undefined {
  const rests = !manager || manager.state === 'stopped' || manager.state === 'idle';
  return rests && !manager?.unanswered && !manager?.continues ? workingText(crew) : undefined;
}

const nobodyLeads = (project: AgentProject): string =>
  hasWorkers(project) ? t`No manager` : t`No agents`;

export function projectStateLabel({
  project,
  standstill,
  now,
}: Omit<ProjectStateProps, 'inHeader'>): string {
  const working = crewAtWork(project);
  if (working) return working;
  return project.manager
    ? stateLabel({ session: project.manager, standstill, now })
    : nobodyLeads(project);
}

export const projectCallsYou = ({ project, standstill, now }: ProjectStateProps): boolean =>
  !crewAtWork(project) &&
  project.manager !== undefined &&
  callsYou({ session: project.manager, standstill, now });

export function ProjectState({
  project,
  standstill,
  now,
  inHeader = false,
  plain = false,
}: ProjectStateProps) {
  const working = crewAtWork(project);
  if (working) return <StateLine label={working} color="$infoText" inHeader={inHeader} />;
  if (!project.manager)
    return <StateLine label={nobodyLeads(project)} color="$textMuted" inHeader={inHeader} />;
  return (
    <SessionState
      inHeader={inHeader}
      plain={plain}
      session={project.manager}
      standstill={standstill}
      now={now}
    />
  );
}
