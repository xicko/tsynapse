import { t } from '@lingui/core/macro';

import { revealHidden } from '@/components/plain-text';
import { isForAgents } from '@/features/nodes/capabilities';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useTellMissing } from '@/queries/missing-parts';

import { knownProviders, providerName } from '../names';
import { useProjects } from '../projects/project-queries';
import { isLoneSession } from '../projects/project-words';

import type { SessionFilter } from './session-filter';

type Named = { readonly value: string; readonly label: string };

function withChosen(choices: readonly Named[], chosen: string | undefined, label: string) {
  const isListed = !chosen || choices.some(({ value }) => value === chosen);
  return [...choices, ...(isListed ? [] : [{ value: chosen, label }])].sort((left, right) =>
    left.label.localeCompare(right.label),
  );
}

export function useFilterChoices({ projectId, provider, nodeId }: SessionFilter) {
  const query = useProjects();
  const nodes = useNodes();
  useTellMissing(query, t`projects`);
  useTellMissing(nodes, t`computers`);
  const projects = (query.data ?? [])
    .filter((project) => !isLoneSession(project) || project.id === projectId)
    .map(({ id, name }) => ({ value: id, label: revealHidden(name) }));
  const computers = (nodes.data ?? [])
    .filter(isForAgents)
    .map(({ id, displayName }) => ({ value: id, label: displayName }));
  const agents = knownProviders.map((name) => ({ value: name, label: providerName(name) }));
  return {
    projects: withChosen(projects, projectId, query.data ? t`Unknown project` : '…'),
    agents: withChosen(agents, provider, providerName(provider ?? '')),
    computers: withChosen(computers, nodeId, nodes.data ? t`Unknown computer` : '…'),
  };
}
