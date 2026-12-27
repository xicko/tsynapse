import { t } from '@lingui/core/macro';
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
    title: t`Open it at the size of this screen?`,
    message: t`It is open on another screen, which then becomes as small as this one.`,
    confirmLabel: t`Open it`,
    icon: 'shell',
    because: 'outside',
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
      const session = sessionTitle(place.session);
      const computer = computers.nameOf(place.session.nodeId);
      const failed = t`Could not open “${session}” on ${computer}`;
      if (!wouldShrink(error)) {
        showFailure(failed, error);
        return undefined;
      }
      if (!(await agreeToShrink())) return undefined;
      return openNew(place, true).catch((failure: unknown) => {
        showFailure(failed, failure);
        return undefined;
      });
    }
  };

  const opening = isCreating && variables && 'nodeId' in variables ? variables.tmux : undefined;
  return { open, openingId: opening?.sessionId };
}
