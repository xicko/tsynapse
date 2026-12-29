import { t } from '@lingui/core/macro';
import type { AgentProject } from '@tsynapse/api';
import { Group, Reveal, SwitchRow } from '@tsynapse/ui';

import { hasEnded } from '../overview/arrange-sessions';
import { useProjects } from '../projects/project-queries';
import { hasWorkers } from '../projects/project-words';

import type { FolderTarget } from './choices';

const isIn =
  ({ nodeId, directory }: FolderTarget) =>
  ({ computers }: AgentProject): boolean =>
    computers.some(
      (computer) => computer.nodeId === nodeId && computer.folders.includes(directory),
    );

export function useLedProject(targets: readonly FolderTarget[]): AgentProject | undefined {
  const { data: projects } = useProjects();
  const [target, ...more] = targets;
  if (!target || more.length > 0) return undefined;
  const project = projects?.find(isIn(target));
  if (!project?.manager || !hasWorkers(project)) return undefined;
  return hasEnded(project.manager) ? undefined : project;
}

type LeadChoiceProps = {
  readonly project: AgentProject | undefined;
  readonly leads: boolean;
  readonly onChange: (leads: boolean) => void;
};

export function LeadChoice({ project, leads, onChange }: LeadChoiceProps) {
  return (
    <Reveal open={project !== undefined} inGap="$4">
      {project ? (
        <Group>
          <SwitchRow
            label={t`Make it the manager`}
            icon="manager"
            hint={t`The manager before stays in the project`}
            value={leads}
            onChange={onChange}
          />
        </Group>
      ) : null}
    </Reveal>
  );
}
