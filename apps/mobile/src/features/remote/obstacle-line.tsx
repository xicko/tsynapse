import { Button } from '@tsynapse/ui';
import { Text, XStack } from 'tamagui';

import type { WayOut } from './obstacles';

type ObstacleLineProps = {
  readonly text: string;
  readonly wayOut: WayOut | undefined;
};

export function ObstacleLine({ text, wayOut }: ObstacleLineProps) {
  return (
    <XStack items="center" justify="space-between" flexWrap="wrap" columnGap="$3" rowGap="$1">
      <Text
        role="alert"
        grow={1}
        shrink={1}
        flexBasis={260}
        py="$1"
        fontSize="$2"
        color="$dangerText"
        select="text"
      >
        {text}
      </Text>
      {wayOut ? (
        <Button height={44} px="$3" onPress={wayOut.onPress}>
          {wayOut.label}
        </Button>
      ) : null}
    </XStack>
  );
}
