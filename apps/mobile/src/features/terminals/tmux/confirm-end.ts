import type { TmuxSession } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';

import { whatEnds } from './tmux-text';

type Ending = {
  readonly name: string;
  readonly computer: string;
  readonly session: TmuxSession | undefined;
};

export function confirmEnd({ name, computer, session }: Ending): Promise<boolean> {
  return confirm({
    title: `End the tmux session “${name}”?`,
    message: whatEnds(session, computer),
    confirmLabel: 'End the session',
    icon: 'power',
    destroys: true,
  });
}
