import { Text } from 'tamagui';

import { isBlank, noName } from './name-parts';
import type { NameProps } from './name-props';

function cutAfter(lines: number | undefined) {
  if (!lines) return {};
  return { numberOfLines: lines, ellipsizeMode: lines === 1 ? 'middle' : 'tail' } as const;
}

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
      {children}
    </Text>
  );
}
