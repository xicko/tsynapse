import { FadeIn, scale } from '@tsynapse/ui';
import { View, XStack } from 'tamagui';

import { useAnswerForks } from '../../forks/answer-forks';
import { ForksMade } from '../../forks/fork-links';
import { useAnswerOpinions } from '../../opinions/answer-opinions';
import { OpinionsMade } from '../../opinions/opinion-row';

import { AnswerActions } from './answer-actions';
import { CopyAndQuote, type Copied } from './copy-and-quote';

const height = scale.size.true;
const noWiderThanTheAnswer = { maxWidth: '100%' } as const;

type AnswerFooterProps = {
  readonly copies: string | undefined;
  readonly what?: Copied;
  readonly sequence?: number | undefined;
  readonly live?: boolean;
};

export function AnswerFooter({
  copies,
  what = 'answer',
  sequence,
  live = false,
}: AnswerFooterProps) {
  const forks = useAnswerForks(sequence);
  const { mayAsk, made, judgedId } = useAnswerOpinions(sequence);
  const hasRow = copies !== undefined;
  const actions = forks ? (
    <AnswerActions answer={forks} mayAsk={mayAsk} live={live} inGap={hasRow ? '$0' : '$3'} />
  ) : null;
  return (
    <>
      {hasRow ? (
        <XStack minH={height} items="flex-start" flexWrap="wrap" gap="$2">
          {live ? null : (
            <FadeIn style={noWiderThanTheAnswer}>
              <XStack flexWrap="wrap" gap="$2">
                <CopyAndQuote text={copies} what={what} />
              </XStack>
            </FadeIn>
          )}
          <View maxW="100%">{actions}</View>
        </XStack>
      ) : (
        actions
      )}
      {forks ? <ForksMade made={forks.made} /> : null}
      <OpinionsMade made={made} judgedId={judgedId} />
    </>
  );
}
