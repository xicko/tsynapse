import { Button, Reveal } from '@tsynapse/ui';
import { Text, XStack, YStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';

import { useBelowBar } from '../bottom-bar';
import { PlainText } from '../text/plain-text-view';

const linesShown = 5;

type ReplyStripProps = {
  readonly offered: string | undefined;
  readonly onTake: () => void;
  readonly onLeave: () => void;
};

export function ReplyStrip({ offered, onTake, onLeave }: ReplyStripProps) {
  const below = useBelowBar();
  return (
    <Reveal open={offered !== undefined}>
      <YStack bg="$surface" borderTopWidth={1} borderColor="$borderColor" pt="$3" pb={below}>
        <PageColumn kind="text" gap="$3">
          <Text role="heading" fontWeight="600">
            The page offers this text for your message
          </Text>
          <PlainText fontSize="$2" color="$textMuted" numberOfLines={linesShown}>
            {offered ?? ''}
          </PlainText>
          <XStack gap="$2" flexWrap="wrap">
            <Button look="primary" grow={1} onPress={onTake}>
              Put it into the message
            </Button>
            <Button look="outline" onPress={onLeave}>
              Leave it
            </Button>
          </XStack>
        </PageColumn>
      </YStack>
    </Reveal>
  );
}
