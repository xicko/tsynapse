import { Button } from '@tsynapse/ui';
import { Spinner, Text, YStack } from 'tamagui';

import type { EarlierEvents } from './timeline';

const earlierHeight = 76;

type EarlierHeaderProps = {
  readonly earlier: EarlierEvents;
  readonly start: string;
  readonly removed: string;
};

export function EarlierHeader({ earlier, start, removed }: EarlierHeaderProps) {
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
        <Text text="center" fontSize="$1" color="$textMuted">
          {earlier.removed ? removed : start}
        </Text>
      )}
    </YStack>
  );
}
