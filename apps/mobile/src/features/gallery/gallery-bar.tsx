import { Moon, PilcrowLeft, PilcrowRight, Sun, SunMoon } from '@tamagui/lucide-icons';
import { IconButton } from '@tsynapse/ui';
import { Segments } from '@tsynapse/ui/choices/segments';
import { View, XStack } from 'tamagui';

import { themeChoices, type ThemeChoice } from '@/theme/theme-store';

import type { Direction } from './in-direction';
import type { Amount } from './mock-data';

const amounts: readonly { readonly value: Amount; readonly label: string }[] = [
  { value: 'small', label: 'Small' },
  { value: 'usual', label: 'Usual' },
  { value: 'lots', label: 'A lot' },
  { value: 'breaking', label: 'Breaking' },
];

const themeIcons = { system: SunMoon, light: Sun, dark: Moon } as const;
const themeNames = { system: 'as the system', light: 'light', dark: 'dark' } as const;

const directionIcons = { ltr: PilcrowRight, rtl: PilcrowLeft } as const;
const directionNames = { ltr: 'left to right', rtl: 'right to left' } as const;

function after(choice: ThemeChoice): ThemeChoice {
  return themeChoices[(themeChoices.indexOf(choice) + 1) % themeChoices.length] ?? 'system';
}

type GalleryBarProps = {
  readonly amount: Amount;
  readonly theme: ThemeChoice;
  readonly direction: Direction;
  readonly onAmount: (amount: Amount) => void;
  readonly onTheme: (theme: ThemeChoice) => void;
  readonly onDirection: (direction: Direction) => void;
};

export function GalleryBar({
  amount,
  theme,
  direction,
  onAmount,
  onTheme,
  onDirection,
}: GalleryBarProps) {
  return (
    <XStack
      items="center"
      gap="$1"
      px="$2"
      py="$2"
      borderTopWidth="$line.hairline"
      borderColor="$borderColor"
      bg="$surface"
    >
      <View flex={1}>
        <Segments label="How much data" choices={amounts} selected={amount} onSelect={onAmount} />
      </View>
      <IconButton
        icon={directionIcons[direction]}
        label={`Direction: ${directionNames[direction]}. Change it`}
        onPress={() => onDirection(direction === 'ltr' ? 'rtl' : 'ltr')}
      />
      <IconButton
        icon={themeIcons[theme]}
        label={`Theme: ${themeNames[theme]}. Change it`}
        onPress={() => onTheme(after(theme))}
      />
    </XStack>
  );
}
