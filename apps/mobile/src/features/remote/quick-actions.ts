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

const swipeDuration = 200;

function press(key: string): DeviceInput {
  return { kind: 'key', key };
}

function swipe(x: number, y: number, toX: number, toY: number): DeviceInput {
  return { kind: 'swipe', x, y, toX, toY, durationMs: swipeDuration };
}

export const quickActionGroups: readonly QuickActionGroup[] = [
  {
    title: 'System',
    rows: [
      [
        { label: 'Wake screen', icon: Sun, input: press('WAKEUP') },
        { label: 'Lock', icon: Lock, input: press('SLEEP') },
        { label: 'Open status bar', icon: ArrowDown, input: swipe(400, 0, 400, 1000) },
      ],
    ],
  },
  {
    title: 'Media',
    rows: [
      [
        { label: 'Mute', icon: VolumeX, input: press('VOLUME_MUTE') },
        { label: 'Vol Up', name: 'Volume up', icon: Volume2, input: press('VOLUME_UP') },
      ],
      [
        { label: 'Play/Pause', icon: Play, input: press('MEDIA_PLAY_PAUSE') },
        { label: 'Vol Down', name: 'Volume down', icon: Volume1, input: press('VOLUME_DOWN') },
      ],
    ],
  },
  {
    title: 'Navigation',
    rows: [
      [null, { label: 'Up', name: 'Arrow up', icon: ChevronUp, input: press('DPAD_UP') }, null],
      [
        { label: 'Left', name: 'Arrow left', icon: ChevronLeft, input: press('DPAD_LEFT') },
        { label: 'Enter', icon: CornerDownLeft, input: press('ENTER') },
        { label: 'Right', name: 'Arrow right', icon: ChevronRight, input: press('DPAD_RIGHT') },
      ],
      [
        null,
        { label: 'Down', name: 'Arrow down', icon: ChevronDown, input: press('DPAD_DOWN') },
        null,
      ],
      [
        { label: 'Back', name: 'Go back', icon: RotateCcw, input: press('BACK') },
        { label: 'Home', icon: Home, input: press('HOME') },
        { label: 'Recents', icon: Menu, input: press('APP_SWITCH') },
      ],
    ],
  },
  {
    title: 'Swipes',
    rows: [
      [
        null,
        { label: 'Up', name: 'Swipe up', icon: ChevronUp, input: swipe(400, 1000, 400, 300) },
        null,
      ],
      [
        { label: 'Left', name: 'Swipe left', icon: ChevronLeft, input: swipe(600, 700, 200, 700) },
        null,
        {
          label: 'Right',
          name: 'Swipe right',
          icon: ChevronRight,
          input: swipe(200, 700, 600, 700),
        },
      ],
      [
        null,
        { label: 'Down', name: 'Swipe down', icon: ChevronDown, input: swipe(400, 300, 400, 1000) },
        null,
      ],
    ],
  },
];
