import { t } from '@lingui/core/macro';
import {
  ArrowDown,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  ChevronUp,
  CornerDownLeft,
  Home,
  Lock,
  Menu,
  Play,
  RotateCcw,
  Sun,
  Volume1,
  Volume2,
  VolumeX,
} from '@tamagui/lucide-icons';

import type { DeviceInput } from './device-input';

export type QuickAction = {
  readonly label: string;
  readonly name?: string;
  readonly icon: typeof Lock;
  readonly input: DeviceInput;
};

export type QuickActionGroup = {
  readonly title: string;
  readonly rows: readonly (readonly (QuickAction | null)[])[];
};

export const homeButton = t({ message: 'Home', context: 'the home button of a phone' });

const swipeDuration = 200;

function press(key: string): DeviceInput {
  return { kind: 'key', key };
}

function swipe(x: number, y: number, toX: number, toY: number): DeviceInput {
  return { kind: 'swipe', x, y, toX, toY, durationMs: swipeDuration };
}

export const quickActionGroups: readonly QuickActionGroup[] = [
  {
    title: t`Screen`,
    rows: [
      [
        { label: t`Wake screen`, icon: Sun, input: press('WAKEUP') },
        { label: t`Lock`, icon: Lock, input: press('SLEEP') },
        { label: t`Open status bar`, icon: ArrowDown, input: swipe(400, 0, 400, 1000) },
      ],
    ],
  },
  {
    title: t`Media`,
    rows: [
      [
        { label: t`Mute`, icon: VolumeX, input: press('VOLUME_MUTE') },
        { label: t`Vol up`, name: t`Volume up`, icon: Volume2, input: press('VOLUME_UP') },
      ],
      [
        { label: t`Play/pause`, icon: Play, input: press('MEDIA_PLAY_PAUSE') },
        { label: t`Vol down`, name: t`Volume down`, icon: Volume1, input: press('VOLUME_DOWN') },
      ],
    ],
  },
  {
    title: t`Navigation`,
    rows: [
      [null, { label: t`Up`, name: t`Arrow up`, icon: ChevronUp, input: press('DPAD_UP') }, null],
      [
        { label: t`Left`, name: t`Arrow left`, icon: ChevronLeft, input: press('DPAD_LEFT') },
        { label: t`Enter`, icon: CornerDownLeft, input: press('ENTER') },
        { label: t`Right`, name: t`Arrow right`, icon: ChevronRight, input: press('DPAD_RIGHT') },
      ],
      [
        null,
        { label: t`Down`, name: t`Arrow down`, icon: ChevronDown, input: press('DPAD_DOWN') },
        null,
      ],
      [
        { label: t`Back`, name: t`Go back`, icon: RotateCcw, input: press('BACK') },
        { label: homeButton, icon: Home, input: press('HOME') },
        { label: t`Recents`, icon: Menu, input: press('APP_SWITCH') },
      ],
    ],
  },
  {
    title: t`Swipes`,
    rows: [
      [
        null,
        { label: t`Up`, name: t`Swipe up`, icon: ChevronUp, input: swipe(400, 1000, 400, 300) },
        null,
      ],
      [
        {
          label: t`Left`,
          name: t`Swipe left`,
          icon: ChevronLeft,
          input: swipe(600, 700, 200, 700),
        },
        null,
        {
          label: t`Right`,
          name: t`Swipe right`,
          icon: ChevronRight,
          input: swipe(200, 700, 600, 700),
        },
      ],
      [
        null,
        {
          label: t`Down`,
          name: t`Swipe down`,
          icon: ChevronDown,
          input: swipe(400, 300, 400, 1000),
        },
        null,
      ],
    ],
  },
];
