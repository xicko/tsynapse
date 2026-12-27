import { plural, t } from '@lingui/core/macro';
import type { Folder, FolderComputer, FolderState, Node } from '@tsynapse/api';
import type { BadgeTone } from '@tsynapse/ui';

import { formatBytes } from '@/features/files/file-facts';
import { sentence } from '@/features/nodes/capabilities';
import { inAList } from '@/language/in-a-list';
import { sinceTime } from '@/time/format-time';

export type ComputerState = { readonly tone: BadgeTone; readonly words: string };

type Seen = {
  readonly folder: Folder;
  readonly nodes: readonly Node[];
  readonly states: readonly FolderState[];
  readonly now: number;
};

const obstacles: Readonly<Record<NonNullable<FolderState['reason']>, string>> = {
  silent: 'Nothing answers there. Often a firewall blocks Syncthing.',
  refused: 'The computer answers, but Syncthing does not listen there.',
  no_way: 'No network leads there now.',
  no_address: 'None of the two can be called. One of them needs macOS 13 or newer.',
  breaks_off: 'The connection begins and breaks off.',
};

const turnedOn: ComputerState = { tone: 'neutral', words: 'Turned on' };

function namesIn(nodes: readonly Node[], ids: readonly string[] = []): string {
  return inAList(
    ids.map((id) => nodes.find((node) => node.id === id)?.displayName ?? t`another computer`),
  );
}

function apart(state: FolderState, { nodes, states, now }: Seen): ComputerState {
  const { folderId, others, reason, since } = state;
  const names = namesIn(nodes, others);
  if (!reason) return { tone: 'info', words: `Looking for ${names}…` };
  const first = states.find(
    (one) => one.folderId === folderId && one.reason === reason && one.since === since,
  );
  if (first !== state) return { tone: 'danger', words: `Cannot reach ${names}.` };
  const reached = since ? `Not reached since ${sinceTime(since, now)}.` : 'It was never reached.';
  return { tone: 'danger', words: `Cannot reach ${names}. ${obstacles[reason]} ${reached}` };
}

function inSync({ others = [] }: FolderState, { folder, nodes }: Seen): ComputerState {
  const isEverywhere = others.length === folder.computers.length - 1;
  return {
    tone: 'success',
    words: isEverywhere ? 'In sync' : `In sync with ${namesIn(nodes, others)}`,
  };
}

function stuck({ files = 0, leftovers = 0 }: FolderState): string {
  const failed = files - leftovers;
  const deleted = plural(leftovers, {
    one: '# folder was deleted elsewhere, but files that stay on this computer are still in it.',
    other:
      '# folders were deleted elsewhere, but files that stay on this computer are still in them.',
  });
  const advice = plural(leftovers, {
    one: 'Take out what you need and delete it here, too.',
    other: 'Take out what you need and delete them here, too.',
  });
  const left = `${deleted} ${advice}`;
  if (leftovers > 0 && failed === 0) return left;
  const words =
    failed > 0
      ? plural(failed, {
          one: '# file cannot be written here. Look at the free room and at the rights of the folder.',
          other:
            '# files cannot be written here. Look at the free room and at the rights of the folder.',
        })
      : t`Syncthing stopped here. Look at the free room and at the rights of the folder.`;
  return leftovers > 0 ? `${words} ${left}` : words;
}

function known(state: FolderState, seen: Seen): ComputerState {
  const { files = 0, bytes = 0 } = state;
  switch (state.state) {
    case 'in_sync':
      return inSync(state, seen);
    case 'ahead':
      return { tone: 'neutral', words: 'Everything is here. Another computer is not done yet.' };
    case 'behind': {
      const size = formatBytes(bytes);
      const words =
        bytes > 0
          ? plural(files, { one: `# change left, ${size}`, other: `# changes left, ${size}` })
          : plural(files, { one: '# change left', other: '# changes left' });
      return { tone: 'info', words };
    }
    case 'working':
      return { tone: 'info', words: 'Comparing the files…' };
    case 'stuck':
      return { tone: 'danger', words: stuck(state) };
    case 'unwatched':
      return {
        tone: 'danger',
        words: 'Changes are noticed here only once a day. This computer cannot watch more files.',
      };
    case 'apart':
      return apart(state, seen);
    case 'alone':
      return { tone: 'neutral', words: 'No other computer of this folder is on.' };
    case 'paused':
      return { tone: 'neutral', words: 'Paused' };
    case 'untold':
    default:
      return turnedOn;
  }
}

export function stateOf(computer: FolderComputer, seen: Seen): ComputerState {
  const { folder, nodes, states } = seen;
  const { nodeId, problem, kept } = computer;
  const node = nodes.find(({ id }) => id === nodeId);
  if (!node) return { tone: 'neutral', words: 'This computer is not known any more.' };
  if (problem) return { tone: 'danger', words: sentence(problem) };
  if (!node.connected) {
    return {
      tone: 'neutral',
      words: kept
        ? 'Off now. It gets the changes when it is on again.'
        : 'Off now. It begins when it is on again.',
    };
  }
  if (!kept) return { tone: 'info', words: 'Getting ready…' };
  const state = states.find((one) => one.folderId === folder.id && one.nodeId === nodeId);
  return state ? known(state, seen) : turnedOn;
}
