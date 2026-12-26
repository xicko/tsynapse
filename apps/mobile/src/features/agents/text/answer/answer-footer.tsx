import { Copy } from '@tamagui/lucide-icons';
import { Button, FadeIn } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import { copyText } from '@/components/copy-text';

import { useAnswerForks } from '../../forks/answer-forks';
import { ForksMade } from '../../forks/fork-links';
import { GoOnButton } from '../../forks/go-on-button';
import { QuoteButton } from '../quote/quote-button';
import { useQuoteDraft } from '../quote/quote-into';

const height = 44;

type AnswerFooterProps = {
  readonly copies: string | undefined;
  readonly sequence?: number | undefined;
  readonly live?: boolean;
};

export function AnswerFooter({ copies, sequence, live = false }: AnswerFooterProps) {
  const draftName = useQuoteDraft();
  const forks = useAnswerForks(sequence);
  const hasRow = copies !== undefined;
  const goOn = forks ? (
    <GoOnButton answer={forks} offered={forks.canGoOn && !live} inGap={hasRow ? '$0' : '$3'} />
  ) : null;
  return (
    <>
      {hasRow ? (
        <XStack minH={height} items="flex-start" flexWrap="wrap" gap="$2">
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
          {goOn}
        </XStack>
      ) : (
        goOn
      )}
      {forks ? <ForksMade made={forks.made} /> : null}
    </>
  );
}
