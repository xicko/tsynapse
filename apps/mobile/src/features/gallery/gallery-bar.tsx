import { Moon, PilcrowLeft, PilcrowRight, Sun, SunMoon } from '@tamagui/lucide-icons';
import { IconButton } from '@tsynapse/ui';
import { Segments } from '@tsynapse/ui/choices/segments';
import { View, XStack } from 'tamagui';

import { themeChoices, type ThemeChoice } from '@/theme/theme-store';

import { choose, type BarChoice } from './bar-choice';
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

export function GalleryBar({ data, theme, direction }: BarChoice) {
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
        <Segments
          label="How much data"
          choices={amounts}
          selected={data}
          onSelect={(amount) => choose({ data: amount })}
        />
      </View>
      <IconButton
        icon={directionIcons[direction]}
        label={`Direction: ${directionNames[direction]}. Change it`}
        onPress={() => choose({ direction: direction === 'ltr' ? 'rtl' : 'ltr' })}
      />
      <IconButton
        icon={themeIcons[theme]}
        label={`Theme: ${themeNames[theme]}. Change it`}
        onPress={() => choose({ theme: after(theme) })}
      />
    </XStack>
  );
}
