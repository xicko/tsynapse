import { t } from '@lingui/core/macro';
import { ChoiceGroup } from '@tsynapse/ui';
import { ColorSpots } from '@tsynapse/ui/choices/color-spots';
import { YStack } from 'tamagui';

import { colorChoices, useThemeStore } from '@/theme/theme-store';

import { LanguageSetting } from './language-setting';

const themes = [
  { value: 'system', label: t`System` },
  { value: 'light', label: t`Light` },
  { value: 'dark', label: t`Dark` },
] as const;

export function LookSettings() {
  const choice = useThemeStore((state) => state.choice);
  const choose = useThemeStore((state) => state.choose);
  const color = useThemeStore((state) => state.color);
  const chooseColor = useThemeStore((state) => state.chooseColor);
  return (
    <YStack gap="$3">
      <ChoiceGroup label={t`Theme`} choices={themes} selected={choice} onSelect={choose} />
      <ColorSpots label={t`Color`} choices={colorChoices} selected={color} onSelect={chooseColor} />
      <LanguageSetting />
    </YStack>
  );
}
