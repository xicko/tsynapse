import { Platform } from 'react-native';

import { breakingAtHyphens, isBlank, noName, onOneLine } from './name-parts';
import type { NameProps } from './name-props';
import { Text } from './text';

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
      {lines === 1 ? onOneLine(children) : knowsHyphens ? children : breakingAtHyphens(children)}
    </Text>
  );
}
