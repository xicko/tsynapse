import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import {
  ChevronLeft,
  Circle,
  Ellipsis,
  Gauge,
  Keyboard as KeyboardIcon,
  Moon,
  Power,
  RotateCw,
  Square,
  Sun,
  Volume1,
  Volume2,
  X,
} from '@tamagui/lucide-icons';
import { Button, showMenu, type MenuItem } from '@tsynapse/ui';
import { Toolbar } from '@tsynapse/ui/content/toolbar';
import type { GestureResponderEvent } from 'react-native';

import type { Bytes } from '@/features/terminals/connection/bytes';
import { keepFocus } from '@/features/terminals/key-bar/keep-focus';

import { homeButton } from '../quick-actions';
import { useRemoteStore } from '../remote-store';

import { backOrWake, press, turn, type KeyName } from './messages';
import { choices } from './quality';

type ScreenBarProps = {
  readonly device: Device;
  readonly isLive: boolean;
  readonly isDark: boolean;
  readonly send: (messages: readonly Bytes[]) => void;
  readonly onDark: (isDark: boolean) => void;
  readonly onKeyboard: (() => void) | undefined;
};

type BarButtonProps = {
  readonly label: string;
  readonly icon: typeof X;
  readonly disabled?: boolean;
  readonly opensMenu?: boolean;
  readonly onPress: (event: GestureResponderEvent) => void;
};

function BarButton({ label, opensMenu = false, ...rest }: BarButtonProps) {
  return (
    <Button
      look="ghost"
      grow={1}
      shrink={1}
      flexBasis={0}
      maxW="$10"
      height="$8"
      p={0}
      aria-label={label}
      {...keepFocus}
      {...(opensMenu ? { 'aria-haspopup': 'menu' } : {})}
      {...rest}
    />
  );
}

export function ScreenBar({ device, isLive, isDark, send, onDark, onKeyboard }: ScreenBarProps) {
  const quality = useRemoteStore((state) => state.quality);
  const chooseQuality = useRemoteStore((state) => state.chooseQuality);
  const leaveScreen = useRemoteStore((state) => state.leaveScreen);
  const tap = (name: KeyName) => () => send(press(name));

  const qualities = choices.map<MenuItem>(({ value, label }) => ({
    name: value,
    label,
    chosen: value === quality,
    run: () => chooseQuality(value),
  }));
  const more: readonly MenuItem[] = [
    { name: 'turn', label: t`Turn the screen`, icon: RotateCw, run: () => send([turn()]) },
    { name: 'louder', label: t`Volume up`, icon: Volume2, run: tap('volumeUp') },
    { name: 'quieter', label: t`Volume down`, icon: Volume1, run: tap('volumeDown') },
    { name: 'power', label: t`Power button`, icon: Power, run: tap('power') },
    {
      name: 'dark',
      label: isDark ? t`Phone display on` : t`Phone display off`,
      icon: isDark ? Sun : Moon,
      run: () => onDark(!isDark),
    },
    { name: 'stop', label: t`Stop`, icon: X, run: leaveScreen },
  ];

  return (
    <Toolbar
      label={t`Buttons of ${{ phone: device.displayName }}`}
      justify="center"
      px="$2"
      borderTopWidth="$line.hairline"
      borderTopColor="$borderColor"
    >
      <BarButton
        label={t`Back`}
        icon={ChevronLeft}
        disabled={!isLive}
        onPress={() => send(backOrWake())}
      />
      <BarButton label={homeButton} icon={Circle} disabled={!isLive} onPress={tap('home')} />
      <BarButton label={t`Recent apps`} icon={Square} disabled={!isLive} onPress={tap('recents')} />
      {onKeyboard ? (
        <BarButton
          label={t`Keyboard`}
          icon={KeyboardIcon}
          disabled={!isLive}
          onPress={onKeyboard}
        />
      ) : null}
      <BarButton
        label={t`Quality`}
        icon={Gauge}
        opensMenu
        onPress={(event) => showMenu(t`Quality`, qualities, event)}
      />
      <BarButton
        label={t`More`}
        icon={Ellipsis}
        opensMenu
        onPress={(event) => showMenu(device.displayName, more, event)}
      />
    </Toolbar>
  );
}
