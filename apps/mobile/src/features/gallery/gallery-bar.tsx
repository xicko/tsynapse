import { Moon, Sun, SunMoon } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import { themeChoices, type ThemeChoice } from '@/theme/theme-store';

import { amounts, type Amount } from './mock-data';

const amountLabels: Readonly<Record<Amount, string>> = {
  small: 'Small',
  usual: 'Usual',
  lots: 'A lot',
  breaking: 'Breaking',
};

const themeIcons = { system: SunMoon, light: Sun, dark: Moon } as const;
const themeNames = { system: 'as the system', light: 'light', dark: 'dark' } as const;

function after(choice: ThemeChoice): ThemeChoice {
  return themeChoices[(themeChoices.indexOf(choice) + 1) % themeChoices.length] ?? 'system';
}

type GalleryBarProps = {
  readonly amount: Amount;
  readonly theme: ThemeChoice;
  readonly onAmount: (amount: Amount) => void;
  readonly onTheme: (theme: ThemeChoice) => void;
};

export function GalleryBar({ amount, theme, onAmount, onTheme }: GalleryBarProps) {
  return (
    <XStack
      items="center"
      gap="$1"
      px="$2"
      py="$2"
      borderTopWidth={1}
      borderColor="$borderColor"
      bg="$surface"
    >
      <XStack flex={1} role="radiogroup" aria-label="How much data" gap="$1">
        {amounts.map((one) => (
          <Button
            key={one}
            role="radio"
            aria-checked={one === amount}
            look={one === amount ? 'selected' : 'ghost'}
            grow={1}
            shrink={1}
            height={44}
            px="$1"
            onPress={() => onAmount(one)}
          >
            <Button.Text fontSize="$2" fontWeight="500" numberOfLines={1}>
              {amountLabels[one]}
            </Button.Text>
          </Button>
        ))}
      </XStack>
      <Button
        look="ghost"
        width={44}
        height={44}
        p={0}
        icon={themeIcons[theme]}
        aria-label={`Theme: ${themeNames[theme]}. Change it`}
        onPress={() => onTheme(after(theme))}
      />
    </XStack>
  );
}
