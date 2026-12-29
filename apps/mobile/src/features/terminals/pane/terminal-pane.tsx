import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';
import { useEffect, useState } from 'react';
import { Platform, useWindowDimensions } from 'react-native';
import { View } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { useHub } from '@/hub/hub-session';
import { hideKeyboard, KeyboardFrame, useKeyboardShown } from '@/keyboard/keyboard-frame';
import { useThemeStore } from '@/theme/theme-store';
import { useThemeColors } from '@/theme/use-theme-colors';

import { useStream, useTerminalLink } from '../connection/use-stream';
import { emulatorTheme } from '../emulator/emulator-theme';
import EmulatorView from '../emulator/emulator-view';
import { savePicture } from '../here/save-picture';
import type { OpenTerminal } from '../here/shells-here';
import { KeyBar } from '../key-bar/key-bar';
import { useTerminalStore } from '../terminal-store';
import { useJoinTerminal, useTerminalExists } from '../terminals-queries';
import { SizeBar } from '../tmux/size-bar';
import { usesTouch } from '../uses-touch';

import { canReadClipboard, readTextOrPicture, tellUnreadable, writeClipboard } from './clipboard';
import { askToOpen } from './open-link';
import { PaneNotice } from './pane-notice';
import { approvePaste } from './paste';
import { sendPicture } from './picture';
import { createTerminalSession } from './terminal-session';
import { useScreenReader } from './use-screen-reader';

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

const tellNotPasted = () =>
  showToast({ title: t`Not pasted`, message: t`The terminal is not connected.`, tone: 'error' });

type TerminalPaneProps = {
  readonly terminal: OpenTerminal;
  readonly computer: string;
  readonly shown: boolean;
  readonly active: boolean;
  readonly returns: number;
  readonly onTitle: (title: string) => void;
  readonly onNews?: () => void;
  readonly onEnd: () => void;
  readonly onReplace: (() => void) | undefined;
  readonly onLeave: () => void;
  readonly onFocusOut: () => void;
};

function useTextSize(): number {
  const { fontScale } = useWindowDimensions();
  const textSize = useTerminalStore((state) => state.textSize);
  return Platform.OS === 'ios' ? textSize * Math.min(fontScale, largestScale) : textSize;
}

export function TerminalPane({
  terminal,
  computer,
  shown,
  active,
  returns,
  onTitle,
  onNews,
  onEnd,
  onReplace,
  onLeave,
  onFocusOut,
}: TerminalPaneProps) {
  const { api } = useHub();
  const link = useTerminalLink(terminal);
  const stillExists = useTerminalExists(terminal);
  const join = useJoinTerminal(terminal.id);
  const [session] = useState(() =>
    createTerminalSession({ link, stillExists, onNews: () => onNews?.() }),
  );
  const { connection, holds, view, run } = session;
  const state = useStream(terminal, connection, onEnd);
  const themeName = useThemeStore(({ theme }) => theme);
  const colors = useThemeColors();
  const screenReader = useScreenReader();
  const fontSize = useTextSize();
  const keyboardShown = useKeyboardShown();
  const rememberSize = useTerminalStore((store) => store.rememberSize);
  const [selected, setSelected] = useState(false);
  const [touch] = useState(usesTouch);
  const hasEnded = state.kind === 'gone' || state.kind === 'exited';
  const isOpen = state.kind === 'open';

  useEffect(() => {
    if (active && isOpen && !touch) run({ do: 'focus' });
  }, [active, isOpen, touch, run, returns]);

  const focus = () => {
    if (!touch) run({ do: 'focus' });
  };

  const paste = async (text: string) => {
    const approved = await approvePaste(text);
    if (approved !== undefined && connection.getState().kind !== 'open') {
      tellNotPasted();
    } else if (approved !== undefined) {
      run({ do: 'paste', text: approved });
    }
    focus();
  };

  const pastePicture = async (address: string) => {
    if (connection.getState().kind !== 'open') {
      tellNotPasted();
      return;
    }
    const path = await (terminal.here
      ? savePicture(address)
      : sendPicture({ api, terminalId: terminal.id, computer }, address));
    if (path === undefined) focus();
    else await paste(path);
  };

  const pasteFromClipboard = async () => {
    const found = await readTextOrPicture();
    if (!found) return;
    if ('picture' in found) await pastePicture(found.picture);
    else await paste(found.text);
  };

  const copy = async (text: string) => {
    await writeClipboard(text);
    focus();
  };

  const notice = (
    <PaneNotice
      state={state}
      nodeId={terminal.nodeId}
      computer={computer}
      phone={Boolean(terminal.deviceId)}
      here={terminal.here}
      tmux={Boolean(terminal.tmux)}
      floats={!hasEnded}
      onRetry={connection.checkNow}
      onTakeBack={connection.takeBack}
      onJoin={() => join.mutate(undefined, { onSuccess: connection.takeBack })}
      onReplace={onReplace}
      onLeave={onLeave}
    />
  );

  return (
    <View flex={1} display={shown ? 'flex' : 'none'}>
      <KeyboardFrame>
        {hasEnded ? notice : <SizeBar terminal={terminal} />}
        <View flex={1} minH={0} overflow="hidden">
          <EmulatorView
            ref={view}
            dom={webView}
            fillsWindow={Platform.OS !== 'web'}
            settings={{
              theme: emulatorTheme(themeName, colors),
              focusColor: colors.outlineColor,
              fontSize,
              label: t`Terminal on ${computer}`,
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
            onPicture={(address) => void pastePicture(address)}
            onUnreadable={tellUnreadable}
            onLink={(target) => void askToOpen(target)}
            onTitle={(title) => onTitle(revealHidden(title.slice(0, longestTitle)))}
            onLeave={onFocusOut}
          />
          {hasEnded ? null : notice}
        </View>
        {touch && active && (!hasEnded || selected) ? (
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
