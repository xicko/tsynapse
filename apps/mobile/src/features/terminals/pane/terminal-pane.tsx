import { socketUrl, type Terminal } from '@tsynapse/api';
import { palette, showToast } from '@tsynapse/ui';
import { useEffect, useEffectEvent, useState, useSyncExternalStore } from 'react';
import { Platform, useWindowDimensions } from 'react-native';
import { View } from 'tamagui';

import { revealHidden } from '@/features/agents/text/plain-text';
import { useHub } from '@/hub/hub-session';
import { useThemeStore } from '@/theme/theme-store';

import { useLifecycle } from '../connection/use-lifecycle';
import { emulatorTheme } from '../emulator/emulator-theme';
import EmulatorView from '../emulator/emulator-view';
import { KeyBar } from '../key-bar/key-bar';
import { useTerminalStore } from '../terminal-store';
import { useTerminalExists } from '../terminals-queries';
import { usesTouch } from '../uses-touch';

import { canReadClipboard, readClipboard, writeClipboard } from './clipboard';
import { hideKeyboard, KeyboardFrame, useKeyboardShown } from './keyboard-frame';
import { askToOpen } from './open-link';
import { PaneNotice } from './pane-notice';
import { approvePaste } from './paste';
import { createTerminalSession, type TerminalSession } from './terminal-session';
import { useScreenReader } from './use-screen-reader';

const outputWindow = 256 * 1024;
const longestTitle = 80;
const largestScale = 2;

const webView = {
  style: { flex: 1 },
  scrollEnabled: false,
  bounces: false,
  hideKeyboardAccessoryView: true,
  automaticallyAdjustContentInsets: false,
  contentInsetAdjustmentBehavior: 'never',
  showsVerticalScrollIndicator: false,
  showsHorizontalScrollIndicator: false,
} as const;

type TerminalPaneProps = {
  readonly terminal: Terminal;
  readonly computer: string;
  readonly shown: boolean;
  readonly returns: number;
  readonly onTitle: (title: string) => void;
  readonly onEnd: () => void;
  readonly onReplace: () => void;
  readonly onLeave: () => void;
  readonly onFocusOut: () => void;
};

function useTextSize(): number {
  const { fontScale } = useWindowDimensions();
  const textSize = useTerminalStore((state) => state.textSize);
  return Platform.OS === 'ios' ? textSize * Math.min(fontScale, largestScale) : textSize;
}

function useSession(terminalId: string): TerminalSession {
  const { hubUrl } = useHub();
  const stillExists = useTerminalExists(terminalId);
  const [session] = useState(() =>
    createTerminalSession({
      url: socketUrl(hubUrl, `/terminals/${terminalId}/stream?window=${outputWindow}`),
      stillExists,
    }),
  );
  useLifecycle(session.connection);
  useEffect(() => session.connection.stop, [session]);
  return session;
}

export function TerminalPane({
  terminal,
  computer,
  shown,
  returns,
  onTitle,
  onEnd,
  onReplace,
  onLeave,
  onFocusOut,
}: TerminalPaneProps) {
  const session = useSession(terminal.id);
  const { connection, holds, view, run } = session;
  const state = useSyncExternalStore(connection.subscribe, connection.getState);
  const themeName = useThemeStore(({ theme }) => theme);
  const screenReader = useScreenReader();
  const fontSize = useTextSize();
  const keyboardShown = useKeyboardShown();
  const rememberSize = useTerminalStore((store) => store.rememberSize);
  const [selected, setSelected] = useState(false);
  const [touch] = useState(usesTouch);
  const hasEnded = state.kind === 'gone' || state.kind === 'exited';
  const isOpen = state.kind === 'open';
  const reportEnd = useEffectEvent(onEnd);

  useEffect(() => {
    if (hasEnded) reportEnd();
  }, [hasEnded]);

  useEffect(() => {
    if (shown && isOpen && !touch) run({ do: 'focus' });
  }, [shown, isOpen, touch, run, returns]);

  const focus = () => {
    if (!touch) run({ do: 'focus' });
  };

  const paste = async (text: string) => {
    const approved = await approvePaste(text);
    if (approved !== undefined && connection.getState().kind !== 'open') {
      showToast({ title: 'Not pasted', message: 'The terminal is not connected.', tone: 'error' });
    } else if (approved !== undefined) {
      run({ do: 'paste', text: approved });
    }
    focus();
  };

  const pasteFromClipboard = async () => {
    const text = await readClipboard();
    if (text) await paste(text);
  };

  const copy = async (text: string) => {
    await writeClipboard(text);
    focus();
  };

  return (
    <View flex={1} display={shown ? 'flex' : 'none'}>
      <KeyboardFrame>
        <View flex={1} minH={0} overflow="hidden">
          <EmulatorView
            ref={view}
            dom={webView}
            fillsWindow={Platform.OS !== 'web'}
            settings={{
              theme: emulatorTheme(themeName),
              focusColor: palette.brand[8],
              fontSize,
              label: `Terminal on ${computer}`,
              touch,
              screenReader,
            }}
            onReady={(size) => {
              rememberSize(size);
              session.start(size);
            }}
            onResize={(size) => {
              rememberSize(size);
              connection.resize(size);
            }}
            onInput={session.receiveInput}
            onBinary={session.receiveBinary}
            onWritten={connection.acknowledge}
            onSelection={setSelected}
            onCopy={(text) => void copy(text)}
            onPaste={(text) => void paste(text)}
            onLink={(target) => void askToOpen(target)}
            onTitle={(title) => onTitle(revealHidden(title.slice(0, longestTitle)))}
            onLeave={onFocusOut}
          />
          <PaneNotice
            state={state}
            computer={computer}
            onRetry={connection.checkNow}
            onTakeBack={connection.takeBack}
            onReplace={onReplace}
            onLeave={onLeave}
          />
        </View>
        {touch && (!hasEnded || selected) ? (
          <KeyBar
            holds={holds}
            onKey={session.press}
            onSymbol={session.insert}
            onPaste={canReadClipboard() ? () => void pasteFromClipboard() : undefined}
            onCopy={selected ? () => run({ do: 'copy' }) : undefined}
            onHideKeyboard={
              keyboardShown
                ? () => {
                    run({ do: 'blur' });
                    hideKeyboard();
                  }
                : undefined
            }
          />
        ) : null}
      </KeyboardFrame>
    </View>
  );
}
