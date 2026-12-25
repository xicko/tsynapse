import type { TmuxSession } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';

import { useComputers } from '@/features/agents/use-computers';
import { showFailure } from '@/hub/show-failure';
import { useContentSize } from '@/navigation/layout-store';

import { likelySize } from '../terminal-store';
import { useOpenTerminal } from '../terminals-queries';

import { useChangeTmux, wouldShrink } from './tmux-queries';
import { sessionTitle } from './tmux-text';

export type TmuxPlace = { readonly session: TmuxSession; readonly windowId?: string };

const agreeToShrink = () =>
  confirm({
    title: 'Open it at the size of this screen?',
    message:
      'Another screen has it open, and the tmux on that computer is too old to keep two sizes. ' +
      'Its window becomes as small as this one until you leave.',
    confirmLabel: 'Open it',
  });

export function useOpenTmux() {
  const space = useContentSize();
  const computers = useComputers();
  const { mutateAsync: create, isPending: isCreating, variables } = useOpenTerminal();
  const { mutateAsync: change, isPending: isChanging } = useChangeTmux();

  const openNew = async ({ session, windowId }: TmuxPlace, fits?: true) => {
    const tmux = { sessionId: session.id, windowId, fits };
    return (await create({ nodeId: session.nodeId, tmux, ...likelySize(space) })).id;
  };

  const showInTerminal = async ({ session, windowId }: TmuxPlace) => {
    const [terminalId] = session.terminalIds;
    if (terminalId === undefined) return undefined;
    const isShown = session.windows.some(({ id, active }) => active && id === windowId);
    if (windowId === undefined || isShown) return terminalId;
    try {
      return (await change({ terminalId, windowId })).id;
    } catch {
      return undefined;
    }
  };

  const open = async (place: TmuxPlace): Promise<string | undefined> => {
    if (isCreating || isChanging) return undefined;
    try {
      const terminalId = await showInTerminal(place);
      return terminalId ?? (await openNew(place));
    } catch (error) {
      const name = `“${sessionTitle(place.session)}” on ${computers.nameOf(place.session.nodeId)}`;
      if (!wouldShrink(error)) {
        showFailure(`Could not open ${name}`, error);
        return undefined;
      }
      if (!(await agreeToShrink())) return undefined;
      return openNew(place, true).catch((failure: unknown) => {
        showFailure(`Could not open ${name}`, failure);
        return undefined;
      });
    }
  };

  const opening = isCreating && variables && 'nodeId' in variables ? variables.tmux : undefined;
  return { open, openingId: opening?.sessionId };
}
