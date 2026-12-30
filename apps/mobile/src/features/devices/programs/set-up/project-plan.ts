import type { AgentClone, AgentProject } from '@tsynapse/api';

const ending = /[\\/]+$/;
const separators = /[\\/]+/;
const inWorktree = /[\\/]\.worktrees[\\/]/;

const separatorOf = (path: string) => (path.includes('\\') ? '\\' : '/');
const partsOf = (path: string) => path.split(separators).filter(Boolean);

function holds(root: string, folder: string): boolean {
  const start = root.replace(ending, '');
  return folder === start || folder.startsWith(`${start}${separatorOf(root)}`);
}

export function folderThere(
  folder: string,
  sourceRoots: readonly string[],
  targetRoots: readonly string[],
): string | undefined {
  const [root] = targetRoots;
  if (root === undefined) return undefined;
  const [own] = sourceRoots
    .filter((one) => holds(one, folder))
    .sort((one, other) => other.length - one.length);
  const below = own === undefined ? [] : partsOf(folder.slice(own.replace(ending, '').length));
  const inside = below.length > 0 ? below : partsOf(folder).slice(-1);
  return [root.replace(ending, ''), ...inside].join(separatorOf(root));
}

export type ProjectOffer = {
  readonly project: Pick<AgentProject, 'id' | 'name' | 'repository'>;
  readonly directory: string;
  readonly clone: AgentClone | undefined;
};

type Wanted = {
  readonly projects: readonly AgentProject[];
  readonly clones: readonly AgentClone[];
  readonly source: string;
  readonly target: string;
  readonly sourceRoots: readonly string[];
  readonly targetRoots: readonly string[];
  readonly foldersThere: readonly string[];
};

function mainFolderOf({ computers }: AgentProject, nodeId: string): string | undefined {
  const folders = computers.find((computer) => computer.nodeId === nodeId)?.folders ?? [];
  const [main] = folders
    .filter((folder) => !inWorktree.test(folder))
    .sort((one, other) => one.length - other.length);
  return main;
}

export function projectsFor(wanted: Wanted): readonly ProjectOffer[] {
  const { projects, clones, source, target, sourceRoots, targetRoots, foldersThere } = wanted;
  const taken = new Set(foldersThere);
  const offers: ProjectOffer[] = [];
  for (const project of projects) {
    const folder = mainFolderOf(project, source);
    const isThere = project.computers.some(({ nodeId }) => nodeId === target);
    const directory = folder && folderThere(folder, sourceRoots, targetRoots);
    if (!project.repository || isThere || !directory || taken.has(directory)) continue;
    taken.add(directory);
    const clone = clones.find(
      (one) => one.nodeId === target && one.projectId === project.id && one.state !== 'done',
    );
    offers.push({ project, directory, clone });
  }
  return offers;
}
