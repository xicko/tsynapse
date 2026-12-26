import type { AgentProject } from '@tsynapse/api';
import { Group, Reveal, SwitchRow } from '@tsynapse/ui';

import { hasEnded } from '../overview/arrange-sessions';
import { useProjects } from '../projects/project-queries';
import { revealHidden } from '../text/plain-text';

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
  return project?.manager && !hasEnded(project.manager) ? project : undefined;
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
            label="Make it the manager"
            hint={`${revealHidden(project.name)} has a manager already. Without this the new agent works beside it.`}
            value={leads}
            onChange={onChange}
          />
        </Group>
      ) : null}
    </Reveal>
  );
}
