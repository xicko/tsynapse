import { plural, t } from '@lingui/core/macro';
import type { Folder, FolderComputer, FolderState, Node } from '@tsynapse/api';
import type { BadgeTone } from '@tsynapse/ui';

import { formatBytes } from '@/features/files/file-facts';
import { inAList } from '@/sentences/in-a-list';
import { sentence } from '@/sentences/sentence';
import { sinceTime } from '@/time/format-time';

export type ComputerState = { readonly tone: BadgeTone; readonly words: string };

type Seen = {
  readonly folder: Folder;
  readonly nodes: readonly Node[];
  readonly states: readonly FolderState[];
  readonly now: number;
};

const obstacles: Readonly<Record<NonNullable<FolderState['reason']>, string>> = {
  silent: t`Nothing answers there. Often a firewall blocks Syncthing.`,
  refused: t`The computer answers, but Syncthing does not listen there.`,
  no_way: t`No network leads there now.`,
  no_address: t`Neither of the two accepts connections. One of them needs macOS 13 or newer.`,
  breaks_off: t`The connection begins and breaks off.`,
};

const turnedOn: ComputerState = { tone: 'neutral', words: t`Turned on` };

function namesIn(nodes: readonly Node[], ids: readonly string[] = []): string {
  return inAList(
    ids.map((id) => nodes.find((node) => node.id === id)?.displayName ?? t`another computer`),
  );
}

function apart(state: FolderState, { nodes, states, now }: Seen): ComputerState {
  const { folderId, others, reason, since } = state;
  const names = namesIn(nodes, others);
  if (!reason) return { tone: 'info', words: t`Looking for ${names}…` };
  const unreached = t`Cannot reach ${names}.`;
  const first = states.find(
    (one) => one.folderId === folderId && one.reason === reason && one.since === since,
  );
  if (first !== state) return { tone: 'danger', words: unreached };
  const reached = since
    ? t`Not reached since ${{ time: sinceTime(since, now) }}.`
    : t`It was never reached.`;
  return { tone: 'danger', words: [unreached, obstacles[reason], reached].join(' ') };
}

function inSync({ others = [] }: FolderState, { folder, nodes }: Seen): ComputerState {
  const isEverywhere = others.length === folder.computers.length - 1;
  return {
    tone: 'success',
    words: isEverywhere ? t`In sync` : t`In sync with ${{ names: namesIn(nodes, others) }}`,
  };
}

function stuck({ files = 0, leftovers = 0, unread = 0 }: FolderState): string {
  const failed = files - leftovers - unread;
  const unreadable =
    unread > 0
      ? plural(unread, {
          one: '# file cannot be read here, so the others do not get it. Check its name and its permissions.',
          other:
            '# files cannot be read here, so the others do not get them. Check their names and permissions.',
        })
      : undefined;
  const deleted = plural(leftovers, {
    one: '# folder was deleted elsewhere, but files that stay on this computer are still in it.',
    other:
      '# folders were deleted elsewhere, but files that stay on this computer are still in them.',
  });
  const advice = plural(leftovers, {
    one: 'Take out what you need and delete it here, too.',
    other: 'Take out what you need and delete them here, too.',
  });
  const left = leftovers > 0 ? `${deleted} ${advice}` : undefined;
  const unwritten =
    failed > 0
      ? plural(failed, {
          one: '# file cannot be written here. Check the free space and the permissions of the folder.',
          other:
            '# files cannot be written here. Check the free space and the permissions of the folder.',
        })
      : undefined;
  const words = [unwritten, unreadable, left].filter((one) => one !== undefined);
  return words.length > 0
    ? words.join(' ')
    : t`Syncthing stopped here. Check the free space and the permissions of the folder.`;
}

function known(state: FolderState, seen: Seen): ComputerState {
  const { files = 0, bytes = 0 } = state;
  switch (state.state) {
    case 'in_sync':
      return inSync(state, seen);
    case 'ahead':
      return { tone: 'neutral', words: t`Everything is here. Another computer is not done yet.` };
    case 'behind': {
      const size = formatBytes(bytes);
      const words =
        bytes > 0
          ? plural(files, { one: `# change left, ${size}`, other: `# changes left, ${size}` })
          : plural(files, { one: '# change left', other: '# changes left' });
      return { tone: 'info', words };
    }
    case 'working':
      return { tone: 'info', words: t`Comparing the files…` };
    case 'stuck':
      return { tone: 'danger', words: stuck(state) };
    case 'unwatched':
      return {
        tone: 'danger',
        words: t`Changes are noticed here only once a day. This computer cannot watch more files.`,
      };
    case 'apart':
      return apart(state, seen);
    case 'alone':
      return { tone: 'neutral', words: t`No other computer of this folder is on.` };
    case 'paused':
      return { tone: 'neutral', words: t`Paused` };
    case 'untold':
    default:
      return turnedOn;
  }
}

export function stateOf(computer: FolderComputer, seen: Seen): ComputerState {
  const { folder, nodes, states } = seen;
  const { nodeId, problem, kept } = computer;
  const node = nodes.find(({ id }) => id === nodeId);
  if (!node) return { tone: 'neutral', words: t`This computer is not known any more.` };
  if (problem) return { tone: 'danger', words: sentence(problem) };
  if (!node.connected) {
    return {
      tone: 'neutral',
      words: kept
        ? t`Off now. It gets the changes when it is on again.`
        : t`Off now. It begins when it is on again.`,
    };
  }
  if (!kept) return { tone: 'info', words: t`Getting ready…` };
  const state = states.find((one) => one.folderId === folder.id && one.nodeId === nodeId);
  return state ? known(state, seen) : turnedOn;
}
