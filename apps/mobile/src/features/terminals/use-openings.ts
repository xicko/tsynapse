import { t } from '@lingui/core/macro';
import type { TmuxSession } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';

import { useDevices } from '@/features/devices/devices-queries';
import { showObstacle } from '@/features/remote/obstacles';
import { useHub } from '@/hub/hub-session';
import { failureLook, showFailure } from '@/hub/show-failure';
import { useContentSize } from '@/navigation/layout-store';
import type { Direction } from '@/navigation/split/layout';

import { askForRoot } from './here/shells-here';
import { shellOf } from './pane-places';
import type { Pane } from './panes';
import { usePlaceName } from './places';
import { askForFolder } from './terminal-folder-sheet';
import { showOptions } from './terminal-options-sheet';
import { likelySize } from './terminal-store';
import { useOpenTerminal, type Place } from './terminals-queries';
import { chooseTerminal } from './terminals-sheet';
import { useOpenTmux } from './tmux/use-open-tmux';
import type { ShownPanes } from './use-shown-panes';

type OpeningOptions = {
  readonly activeId: string | undefined;
  readonly shown: ShownPanes;
  readonly onReturn: () => void;
};

export function useOpenings({ activeId, shown, onReturn }: OpeningOptions) {
  const { place, leave, titles } = shown;
  const space = useContentSize();
  const { api } = useHub();
  const nameOfPlace = usePlaceName();
  const { data: devices } = useDevices();
  const { mutate, isPending, variables } = useOpenTerminal();
  const { open: openTmux, openingId } = useOpenTmux();

  const openAt = async (where: Place, direction?: Direction) => {
    if ('here' in where && where.here === 'root' && !(await askForRoot())) return;
    mutate(
      { ...where, ...likelySize(space) },
      {
        onSuccess: ({ id }) => place(id, direction),
        onError: (error) => {
          if ('here' in where) {
            const title = t`Could not open a shell on this phone`;
            showToast({ title, message: t`Try again.`, tone: 'error' });
            return;
          }
          const title = t`Could not open a terminal on ${{ computer: nameOfPlace(where) }}`;
          const phone =
            'deviceId' in where ? devices?.find(({ id }) => id === where.deviceId) : undefined;
          if (phone) showObstacle(failureLook(title, error), error, phone, api);
          else showFailure(title, error);
        },
      },
    );
  };

  const showTmux = async (session: TmuxSession, direction?: Direction) => {
    const terminalId = await openTmux({ session });
    if (terminalId !== undefined) place(terminalId, direction);
  };

  const openInFolder = async (nodeId: string, direction?: Direction) => {
    const onOpened = (id: string) => place(id, direction);
    await askForFolder({ nodeId, computer: nameOfPlace({ nodeId }), onOpened });
    onReturn();
  };

  const choose = async (direction?: Direction) => {
    const choice = await chooseTerminal({ activeId, titles });
    if (choice?.kind === 'folder') {
      await openInFolder(choice.nodeId, direction);
      return;
    }
    if (choice?.kind === 'show') place(choice.terminalId, direction);
    else if (choice?.kind === 'closed') leave(choice.terminalId);
    else if (choice?.kind === 'open') await openAt({ nodeId: choice.nodeId }, direction);
    else if (choice?.kind === 'here') await openAt({ here: choice.here }, direction);
    else if (choice?.kind === 'phone') await openAt(shellOf(choice.deviceId), direction);
    else if (choice?.kind === 'tmux') void showTmux(choice.session, direction);
    onReturn();
  };

  const showOptionsOf = async ({ terminal }: Pane) => {
    const computer = nameOfPlace(terminal);
    if ((await showOptions({ terminal, computer })) === 'closed') leave(terminal.id);
    onReturn();
  };

  return {
    opening: isPending ? variables : undefined,
    openingTmux: openingId,
    openAt,
    showTmux,
    openInFolder,
    choose,
    showOptionsOf,
  };
}
