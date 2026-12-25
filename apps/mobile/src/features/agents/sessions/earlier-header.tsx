import { Button } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { Spinner, Text, YStack } from 'tamagui';

import type { EarlierEvents } from './timeline';

const earlierHeight = 76;

type EarlierHeaderProps = {
  readonly earlier: EarlierEvents;
  readonly start: string;
  readonly removed: string;
  readonly origin?: ReactNode;
};

export function EarlierHeader({ earlier, start, removed, origin }: EarlierHeaderProps) {
  const { available, loading, failed, load } = earlier;
  return (
    <YStack minH={earlierHeight} items="center" justify="center" gap="$2">
      {loading ? <Spinner color="$color" /> : null}
      {failed && !loading ? (
        <Text role="alert" color="$dangerText">
          Could not load what happened before.
        </Text>
      ) : null}
      {available && !loading ? <Button onPress={load}>Show earlier</Button> : null}
      {available || loading ? null : (
        <>
          <Text text="center" fontSize="$1" color="$textMuted">
            {earlier.removed ? removed : start}
          </Text>
          {origin}
        </>
      )}
    </YStack>
  );
}
