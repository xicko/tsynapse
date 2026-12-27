import { Button, Problem, scale } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import type { WayOut } from './obstacles';

type ObstacleLineProps = {
  readonly text: string;
  readonly wayOut: WayOut | undefined;
};

export function ObstacleLine({ text, wayOut }: ObstacleLineProps) {
  return (
    <XStack items="center" justify="space-between" flexWrap="wrap" columnGap="$3" rowGap="$1">
      <Problem grow={1} shrink={0} flexBasis={scale.width.short} maxW="100%" py="$1" select="text">
        {text}
      </Problem>
      {wayOut ? (
        <Button height="$true" px="$3" onPress={wayOut.onPress}>
          {wayOut.label}
        </Button>
      ) : null}
    </XStack>
  );
}
