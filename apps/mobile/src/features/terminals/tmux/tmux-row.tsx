import { t } from '@lingui/core/macro';
import type { TmuxSession } from '@tsynapse/api';

import { showFailure } from '@/hub/show-failure';
import { useNow } from '@/time/use-now';

import { RowToClose } from '../row-to-close';

import { confirmEnd } from './confirm-end';
import { useEndTmux } from './tmux-queries';
import { sessionDetails, sessionTitle } from './tmux-text';

type TmuxRowProps = {
  readonly session: TmuxSession;
  readonly computer: string;
  readonly busy: boolean;
  readonly onOpen: () => void;
};

export function TmuxRow({ session, computer, busy, onOpen }: TmuxRowProps) {
  const ending = useEndTmux(session);
  const name = sessionTitle(session);
  const details = sessionDetails(session, useNow());

  const end = async () => {
    if (!(await confirmEnd({ name, computer, session }))) return;
    await ending
      .mutateOnce()
      ?.catch((error: unknown) => showFailure(t`Could not end “${name}”`, error));
  };

  return (
    <RowToClose
      title={busy ? t`Opening ${name}…` : name}
      details={details}
      busy={busy}
      aria-label={t`Open the tmux session ${name} on ${computer}, ${details}`}
      onPress={onOpen}
      close={{
        'aria-label': t`End the tmux session ${name} on ${computer}`,
        busy: ending.isPending,
        onPress: () => void end(),
      }}
    />
  );
}
