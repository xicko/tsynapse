import { Text } from 'tamagui';

import { isBlank, noName } from './name-parts';
import type { NameProps } from './name-props';

export function Name({ children, lines, ...look }: NameProps) {
  if (isBlank(children)) {
    return (
      <Text {...look} color="$textMuted">
        {noName}
      </Text>
    );
  }
  return (
    <Text {...look} {...(lines ? { numberOfLines: lines, ellipsizeMode: 'middle' } : {})}>
      {children}
    </Text>
  );
}
