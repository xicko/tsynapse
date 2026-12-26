import type { Device } from '@tsynapse/api';
import { Eye } from '@tamagui/lucide-icons';
import { Button, EmptyState, faded, FadeIn, tamaguiConfig } from '@tsynapse/ui';
import { useState } from 'react';
import { Platform } from 'react-native';
import { View, YStack } from 'tamagui';

import { usesTouch } from '@/features/terminals/uses-touch';
import { hideKeyboard, KeyboardFrame, useKeyboardShown } from '@/keyboard/keyboard-frame';
import { useThemeStore } from '@/theme/theme-store';

import { useRemoteStore } from '../remote-store';

import PlayerView from './player/player-view';
import { ScreenBar } from './screen-bar';
import { ScreenNotice } from './screen-notice';
import { useScreen } from './use-screen';

const filling = { flex: 1 } as const;

const webView = {
  style: { flex: 1, backgroundColor: 'transparent' },
  scrollEnabled: false,
  bounces: false,
  hideKeyboardAccessoryView: true,
  automaticallyAdjustContentInsets: false,
  contentInsetAdjustmentBehavior: 'never',
  mediaPlaybackRequiresUserAction: false,
  allowsInlineMediaPlayback: true,
} as const;

function LiveScreen({ device }: { readonly device: Device }) {
  const { player, connection, state, run, send, forward } = useScreen(device);
  const leaveScreen = useRemoteStore((store) => store.leaveScreen);
  const themeName = useThemeStore(({ theme }) => theme);
  const isKeyboardShown = useKeyboardShown();
  const [touch] = useState(usesTouch);
  const [isShown, setShown] = useState(false);
  const [isUnable, setUnable] = useState(false);
  const [isDark, setDark] = useState(false);
  const isLive = state.kind === 'live';

  const darken = (next: boolean) => {
    setDark(next);
    connection.darken(next);
  };
  const toggleKeyboard = () => {
    run({ do: isKeyboardShown ? 'blur' : 'focus' });
    if (isKeyboardShown) hideKeyboard();
  };

  return (
    <KeyboardFrame>
      <View flex={1} minH={0} overflow="hidden">
        <View
          flex={1}
          m="$3"
          opacity={isLive || !isShown ? 1 : faded.off}
          pointerEvents={isLive ? 'auto' : 'none'}
        >
          <PlayerView
            ref={player}
            dom={webView}
            fillsWindow={Platform.OS !== 'web'}
            settings={{
              label: `Screen of ${device.displayName}`,
              focusColor: tamaguiConfig.themes[themeName].outlineColor.val,
              touch,
            }}
            onReady={connection.askAgain}
            onShown={() => setShown(true)}
            onFresh={connection.askAgain}
            onSlow={connection.slowDown}
            onUnable={() => setUnable(true)}
            onFit={connection.fit}
            onMessage={forward}
          />
        </View>
        {isLive && isShown && !isUnable ? null : (
          <ScreenNotice
            device={device}
            state={state}
            isUnable={isUnable}
            onRetry={state.kind === 'waiting' ? connection.resume : connection.start}
            onLeave={leaveScreen}
          />
        )}
      </View>
      <ScreenBar
        device={device}
        isLive={isLive}
        isDark={isDark}
        send={send}
        onDark={darken}
        onKeyboard={touch ? toggleKeyboard : undefined}
      />
    </KeyboardFrame>
  );
}

function AskFirst({ device }: { readonly device: Device }) {
  const askForScreen = useRemoteStore((state) => state.askForScreen);
  return (
    <YStack flex={1} justify="center" pb="$10">
      <EmptyState
        title={`The screen of ${device.displayName}`}
        message="See it here and use it with the mouse, the keyboard or your fingers. The phone does not show that somebody looks."
      >
        <Button look="primary" icon={Eye} height={48} onPress={() => askForScreen(device.id)}>
          Show the screen
        </Button>
      </EmptyState>
    </YStack>
  );
}

export function ScreenPane({ device }: { readonly device: Device }) {
  const isWanted = useRemoteStore(({ screenRequest }) => screenRequest?.deviceId === device.id);
  return (
    <FadeIn key={String(isWanted)} quick style={filling}>
      {isWanted ? <LiveScreen device={device} /> : <AskFirst device={device} />}
    </FadeIn>
  );
}
