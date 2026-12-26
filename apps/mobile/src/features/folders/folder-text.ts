import type { Folder, FolderCheck, FolderComputer, Node } from '@tsynapse/api';
import type { BadgeTone } from '@tsynapse/ui';

import { formatBytes } from '@/features/files/file-facts';
import { obstacleTo, sentence, type Obstacle } from '@/features/nodes/capabilities';

const mostBytes = 1_000_000_000;
const mostFiles = 10_000;

const notOffered: Obstacle = {
  title: 'Not turned on there',
  help: 'Turn on "Keep folders equal" there, in the settings of the desktop app, or name folders when you run the install command again.',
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

export const countOf = (count: number, one: string) =>
  `${count.toLocaleString('en-US')} ${one}${count === 1 ? '' : 's'}`;

export function namesOf(names: readonly string[]): string {
  if (names.length < 2) return names.join('');
  return `${names.slice(0, -1).join(', ')} and ${names.at(-1)}`;
}

export type ComputerState = { readonly tone: BadgeTone; readonly words: string };

export function stateOf(computer: FolderComputer, node: Node | undefined): ComputerState {
  if (!node) return { tone: 'neutral', words: 'This computer is not known any more.' };
  if (computer.problem) return { tone: 'danger', words: sentence(computer.problem) };
  if (!node.connected) {
    return {
      tone: 'neutral',
      words: computer.kept
        ? 'Off now. It gets the changes when it is on again.'
        : 'Off now. It begins when it is on again.',
    };
  }
  return computer.kept
    ? { tone: 'success', words: 'Kept equal' }
    : { tone: 'info', words: 'Getting ready…' };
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
  if (check.away) return 'Off now. It looks at the place when it is on again.';
  if (!hasFiles(check)) return 'No files there yet';
  const files = countOf(check.files, 'file');
  return `${check.more ? 'More than ' : ''}${files} there already (${formatBytes(check.bytes)})`;
}

type Overview = { readonly detail?: string; readonly problem?: string };

export function overviewOf(folders: readonly Folder[], nodes: readonly Node[]): Overview {
  if (folders.length === 0) return { detail: 'The same files on several computers' };
  const troubled = folders.filter(({ computers }) =>
    computers.some(({ nodeId, problem }) => problem && nodes.some(({ id }) => id === nodeId)),
  );
  if (troubled.length === 0) return { detail: namesOf(folders.map(({ name }) => name)) };
  const verb = troubled.length === 1 ? 'needs' : 'need';
  return { problem: `${namesOf(troubled.map(({ name }) => name))} ${verb} a look` };
}
