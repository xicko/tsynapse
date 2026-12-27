import { t } from '@lingui/core/macro';
import { Button, Reveal, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';
import { useBelowBar } from '@/features/agents/bottom-bar';
import { PlainText } from '@/features/agents/text/plain-text-view';

const linesShown = 5;

export type OfferWords = { readonly heading: string; readonly take: string };

type ReplyStripProps = {
  readonly words: OfferWords;
  readonly offered: string | undefined;
  readonly onTake: () => void;
  readonly onLeave: () => void;
};

export function ReplyStrip({ words, offered, onTake, onLeave }: ReplyStripProps) {
  const below = useBelowBar();
  return (
    <Reveal open={offered !== undefined}>
      <YStack
        bg="$surface"
        borderTopWidth="$line.hairline"
        borderColor="$borderColor"
        pt="$3"
        pb={below}
      >
        <PageColumn kind="text" gap="$3">
          <Text role="heading" fontWeight="600">
            {words.heading}
          </Text>
          <PlainText fontSize="$2" color="$textMuted" numberOfLines={linesShown}>
            {offered ?? ''}
          </PlainText>
          <XStack gap="$2" flexWrap="wrap">
            <Button look="primary" grow={1} onPress={onTake}>
              {words.take}
            </Button>
            <Button look="outline" onPress={onLeave}>{t`Leave it`}</Button>
          </XStack>
        </PageColumn>
      </YStack>
    </Reveal>
  );
}
