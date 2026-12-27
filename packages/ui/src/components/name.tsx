import { Platform } from 'react-native';
import { Text } from 'tamagui';

import { breakingAtHyphens, isBlank, noName } from './name-parts';
import type { NameProps } from './name-props';

function cutAfter(lines: number | undefined) {
  if (!lines) return {};
  return { numberOfLines: lines, ellipsizeMode: lines === 1 ? 'middle' : 'tail' } as const;
}

const knowsHyphens = Platform.OS !== 'android';

export function Name({ children, lines, ...look }: NameProps) {
  if (isBlank(children)) {
    return (
      <Text {...look} color="$textMuted">
        {noName}
      </Text>
    );
  }
  return (
    <Text {...look} {...cutAfter(lines)}>
      {knowsHyphens || lines === 1 ? children : breakingAtHyphens(children)}
    </Text>
  );
}
