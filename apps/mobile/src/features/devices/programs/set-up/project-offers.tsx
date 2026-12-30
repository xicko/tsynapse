import { plural, t } from '@lingui/core/macro';
import type { AgentClone, Node } from '@tsynapse/api';

import { useProjects } from '@/features/agents/projects/project-queries';
import { useAgentFolders } from '@/features/agents/start/folder-queries';
import { isOffered, useProviders } from '@/features/agents/use-providers';
import { sentence } from '@/sentences/sentence';

import { useCloneProjects, useClones } from './clone-queries';
import { projectsFor } from './project-plan';
import { TakeOver } from './take-over';

type ProjectOffersProps = { readonly node: Node; readonly source: string };

const nothing: readonly never[] = [];

function stateOf(clone: AgentClone | undefined, directory: string): string {
  if (clone?.state === 'goes') return t`Cloning into ${directory}`;
  if (clone?.state === 'waits') return t`Waits for another clone`;
  return directory;
}

const whatIsMissing = (computer: string, hasAgents: boolean) =>
  hasAgents
    ? t`Update tsynapse on ${computer} first. Then projects can be cloned there.`
    : t`Allow agents on ${computer} first. Then projects can be cloned there.`;

export function ProjectOffers({ node, source }: ProjectOffersProps) {
  const { data: projects } = useProjects();
  const { data: providers } = useProviders();
  const { data: clones = nothing } = useClones();
  const { data: folders } = useAgentFolders(node.id);
  const { mutate, isPending } = useCloneProjects();
  const at = (nodeId: string) => providers?.items.filter((one) => one.nodeId === nodeId) ?? nothing;
  const agents = at(node.id);
  const there = agents.find((one) => isOffered(one, 'clone'));
  const offers = projectsFor({
    projects: projects ?? nothing,
    clones,
    source,
    target: node.id,
    sourceRoots: at(source)[0]?.directories ?? nothing,
    targetRoots: there?.directories ?? nothing,
    foldersThere: folders?.items.map(({ path }) => path) ?? nothing,
  });
  const hasProjects = projects?.some(
    ({ repository, computers }) =>
      repository !== undefined && computers.some(({ nodeId }) => nodeId === source),
  );
  return (
    <TakeOver
      label={t`Projects`}
      note={
        providers && !there && hasProjects
          ? whatIsMissing(node.displayName, agents.length > 0)
          : undefined
      }
      rows={offers.map(({ project, directory, clone }) => ({
        key: project.id,
        label: project.name,
        explanation: stateOf(clone, directory),
        error: clone?.problem ? sentence(clone.problem) : undefined,
        isGoing: clone !== undefined && clone.state !== 'failed',
      }))}
      take={(count) =>
        plural(count, { 0: 'Nothing is chosen', one: 'Clone # project', other: 'Clone # projects' })
      }
      busy={isPending}
      onTake={(keys) =>
        mutate({
          nodeId: node.id,
          projects: offers
            .filter(({ project }) => keys.includes(project.id))
            .map(({ project, directory }) => ({ projectId: project.id, directory })),
        })
      }
    />
  );
}
