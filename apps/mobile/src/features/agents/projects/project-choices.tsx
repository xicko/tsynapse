import { t } from '@lingui/core/macro';
import type { AgentProject } from '@tsynapse/api';
import { FolderGit2, Folder } from '@tamagui/lucide-icons';
import { EmptyState, Group, Row } from '@tsynapse/ui';

import { revealHidden } from '@/components/plain-text';
import { QueryView } from '@/queries/query-view';

import { useComputers } from '../use-computers';

import { useProjects } from './project-queries';
import { isLoneSession } from './project-words';

type ProjectChoicesProps = {
  readonly except: string | undefined;
  readonly busy: string | undefined;
  readonly onChoose: (project: AgentProject) => void;
};

function byName(left: AgentProject, right: AgentProject): number {
  return left.name.localeCompare(right.name);
}

export function ProjectChoices({ except, busy, onChoose }: ProjectChoicesProps) {
  const { nameOf } = useComputers();
  return (
    <QueryView
      query={useProjects()}
      loading={t`Loading the projects…`}
      failed={t`Could not load the projects`}
      fits="content"
    >
      {(projects) => {
        const possible = (projects ?? [])
          .filter((project) => !isLoneSession(project) && project.id !== except)
          .sort(byName);
        if (possible.length === 0) {
          return (
            <EmptyState
              title={t`No other project yet`}
              message={t`A project appears as soon as an agent works in its folder.`}
            />
          );
        }
        return (
          <Group>
            {possible.map((project) => (
              <Row
                key={project.id}
                title={revealHidden(project.name)}
                detail={project.computers.map(({ nodeId }) => nameOf(nodeId)).join(', ')}
                icon={project.kind === 'repository' ? FolderGit2 : Folder}
                busy={busy === project.id}
                disabled={busy !== undefined && busy !== project.id}
                onPress={() => onChoose(project)}
              />
            ))}
          </Group>
        );
      }}
    </QueryView>
  );
}
