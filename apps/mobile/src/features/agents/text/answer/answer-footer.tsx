import { Copy, Split } from '@tamagui/lucide-icons';
import { Button, FadeIn, Reveal } from '@tsynapse/ui';
import { View, XStack } from 'tamagui';

import { copyText } from '@/components/copy-text';

import { useAnswerForks } from '../../forks/answer-forks';
import { ForksMade } from '../../forks/fork-links';
import { openFork } from '../../forks/open-fork';

const height = 44;

type AnswerFooterProps = {
  readonly copies: string | undefined;
  readonly sequence?: number | undefined;
  readonly live?: boolean;
};

export function AnswerFooter({ copies, sequence, live = false }: AnswerFooterProps) {
  const forks = useAnswerForks(sequence);
  const goOn = forks ? (
    <Reveal open={forks.canGoOn && !live} inGap={copies === undefined ? '$3' : '$0'}>
      <View items="flex-start">
        <Button
          look="outline"
          icon={Split}
          color="$textMuted"
          aria-label="Go on from here in a new session"
          aria-haspopup="dialog"
          onPress={() => openFork(forks)}
        >
          Go on from here
        </Button>
      </View>
    </Reveal>
  ) : null;
  return (
    <>
      {copies === undefined ? (
        goOn
      ) : (
        <XStack minH={height} items="flex-start" flexWrap="wrap" gap="$2">
          {live ? null : (
            <FadeIn>
              <Button
                look="outline"
                icon={Copy}
                color="$textMuted"
                onPress={() => void copyText(copies, 'Answer')}
              >
                Copy answer
              </Button>
            </FadeIn>
          )}
          {goOn}
        </XStack>
      )}
      {forks ? <ForksMade made={forks.made} inGap="$3" /> : null}
    </>
  );
}
