import { plural, t } from '@lingui/core/macro';
import type { Folder, FolderCheck, FolderComputer, Node } from '@tsynapse/api';

import { formatBytes } from '@/features/files/file-facts';
import { obstacleTo, type Obstacle } from '@/features/nodes/capabilities';
import { inAList } from '@/sentences/in-a-list';

const mostBytes = 1_000_000_000;
const mostFiles = 10_000;

export const notOffered: Obstacle = {
  title: t`Not turned on there`,
  help: t`Turn on "Sync folders" in the app there. Without the app, run the install command again with the folders.`,
};

export type Helper = { readonly node: Node; readonly obstacle?: Obstacle };

export function helpersOf(nodes: readonly Node[]): readonly Helper[] {
  return nodes
    .filter(({ leftTailnet }) => !leftTailnet)
    .map((node) => {
      const isWithheld = node.withheldCapabilities.some(
        ({ capability }) => capability === 'folders',
      );
      if (node.capabilities.includes('folders') && !isWithheld) return { node };
      const obstacle = obstacleTo(node, 'folders', notOffered);
      return obstacle ? { node, obstacle } : { node };
    });
}

export function canBeAddedAgain(
  { computers }: Folder,
  { problem }: FolderComputer,
  { connected, capabilities }: Node,
): boolean {
  return Boolean(problem) && connected && capabilities.includes('folders') && computers.length > 1;
}

export const hasFiles = ({ files, more }: FolderCheck) => files > 0 || more === true;

export const isLarge = ({ files, bytes, more }: FolderCheck) =>
  more === true || files > mostFiles || bytes > mostBytes;

export function contentsOf(check: FolderCheck): string {
  if (check.away) return t`Off now. It looks at the place when it is on again.`;
  if (!hasFiles(check)) return t`No files there yet`;
  const { files, more } = check;
  const size = formatBytes(check.bytes);
  return more
    ? plural(files, {
        one: `More than # file there already (${size})`,
        other: `More than # files there already (${size})`,
      })
    : plural(files, {
        one: `# file there already (${size})`,
        other: `# files there already (${size})`,
      });
}

type Overview = { readonly detail?: string; readonly problem?: string };

export function overviewOf(folders: readonly Folder[], nodes: readonly Node[]): Overview {
  if (folders.length === 0) return { detail: t`The same files on several computers` };
  const troubled = folders.filter(({ computers }) =>
    computers.some(({ nodeId, problem }) => problem && nodes.some(({ id }) => id === nodeId)),
  );
  if (troubled.length === 0) return { detail: inAList(folders.map(({ name }) => name)) };
  const names = inAList(troubled.map(({ name }) => name));
  return {
    problem: plural(
      { count: troubled.length },
      { one: `${names} needs a look`, other: `${names} need a look` },
    ),
  };
}
