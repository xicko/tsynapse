import { t } from '@lingui/core/macro';
import type { TmuxSession } from '@tsynapse/api';
import { BottomSheet } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';

import { useStillShown } from '@/components/use-still-shown';
import { useTellMissing } from '@/queries/missing-parts';
import { openSheet } from '@/sheets/open-sheet';

import { useTerminalsHere, type OnThisPhone } from './here/shells-here';
import { TerminalChoices, type TerminalTitles } from './terminal-choices';
import { useAllTerminals } from './terminals-queries';
import { useTmuxSessions } from './tmux/tmux-queries';

const sheetId = 'terminals-sheet';

type TerminalChoice =
  | { readonly kind: 'show' | 'closed'; readonly terminalId: string }
  | { readonly kind: 'open' | 'folder'; readonly nodeId: string }
  | ({ readonly kind: 'here' } & OnThisPhone)
  | { readonly kind: 'phone'; readonly deviceId: string }
  | { readonly kind: 'tmux'; readonly session: TmuxSession };

type TerminalsRequest = { readonly activeId: string | undefined; readonly titles: TerminalTitles };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'terminals-sheet': SheetDefinition<{
      payload: TerminalsRequest;
      returnValue: TerminalChoice | undefined;
    }>;
  }
}

export function chooseTerminal(request: TerminalsRequest): Promise<TerminalChoice | undefined> {
  return openSheet(sheetId, request);
}

export function TerminalsSheet({ payload }: SheetProps<'terminals-sheet'>) {
  const query = useAllTerminals(true);
  const here = useTerminalsHere();
  useTellMissing(query, t`open terminals`);
  const tmuxSessions = useTmuxSessions(true);
  const shown = useStillShown();
  const answer = (choice: TerminalChoice) => void SheetManager.hide(sheetId, { payload: choice });
  return (
    <BottomSheet id={sheetId} title={t`Terminals`}>
      <TerminalChoices
        here
        terminals={query.data ?? here}
        tmuxSessions={tmuxSessions}
        titles={payload?.titles ?? {}}
        activeId={payload?.activeId}
        onShow={(terminalId) => answer({ kind: 'show', terminalId })}
        onClosed={(terminalId) => {
          if (shown.current && terminalId === payload?.activeId) {
            answer({ kind: 'closed', terminalId });
          }
        }}
        onOpen={(nodeId) => answer({ kind: 'open', nodeId })}
        onChooseFolder={(nodeId) => answer({ kind: 'folder', nodeId })}
        onOpenHere={(on) => answer({ kind: 'here', ...on })}
        onOpenPhone={(deviceId) => answer({ kind: 'phone', deviceId })}
        onOpenTmux={(session) => answer({ kind: 'tmux', session })}
      />
    </BottomSheet>
  );
}
