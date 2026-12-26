import { Copy } from '@tamagui/lucide-icons';
import { Button, FadeIn } from '@tsynapse/ui';
import { View, XStack } from 'tamagui';

import { copyText } from '@/components/copy-text';

import { QuoteButton } from '../quote/quote-button';
import { useQuoteDraft } from '../quote/quote-into';

const height = 44;

type AnswerFooterProps = {
  readonly copies: string | undefined;
  readonly sequence?: number | undefined;
  readonly live?: boolean;
};

export function AnswerFooter({ copies, live = false }: AnswerFooterProps) {
  const draftName = useQuoteDraft();
  if (copies === undefined) return null;
  return (
    <View minH={height} items="flex-start">
      {live ? null : (
        <FadeIn>
          <XStack gap="$2">
            <Button
              look="outline"
              icon={Copy}
              color="$textMuted"
              onPress={() => void copyText(copies, 'Answer')}
            >
              Copy answer
            </Button>
            {draftName ? <QuoteButton answer={copies} draftName={draftName} /> : null}
          </XStack>
        </FadeIn>
      )}
      {forks ? <ForksMade made={forks.made} /> : null}
    </>
  );
}
