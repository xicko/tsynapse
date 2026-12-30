import { t } from '@lingui/core/macro';
import { Reveal } from '@tsynapse/ui';
import { QuietActions } from '@tsynapse/ui/content/quiet-actions';
import { View } from 'tamagui';

import { useReadAloudAction } from '../../aloud/use-read-aloud-action';
import { useAnswerForks } from '../../forks/answer-forks';
import { ForksMade } from '../../forks/fork-links';
import { useAnswerOpinions } from '../../opinions/answer-opinions';
import { OpinionsMade } from '../../opinions/opinion-row';
import { useQuoteAction } from '../quote/use-quote-action';

import { CopyTextOf, type Copied } from './copy-text-of';
import { useAnswerActions } from './use-answer-actions';

const closer = '$-1';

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
  const quote = useQuoteAction(copies).map((action) => ({ ...action, inMenu: true }));
  const actions = useAnswerActions(forks, { mayAsk, live });
  const aloud = useReadAloudAction(forks, copies);
  const more = t`More for this answer`;
  return (
    <>
      {copies === undefined ? (
        <Reveal open={actions.length > 0} inGap="$3">
          <QuietActions more={more} actions={actions} />
        </Reveal>
      ) : (
        <View mt={closer} minH="$6">
          {live ? null : (
            <QuietActions more={more} actions={[...actions, ...aloud, ...quote]}>
              <CopyTextOf text={copies} what={what} />
            </QuietActions>
          )}
        </View>
      )}
      {forks ? <ForksMade made={forks.made} /> : null}
      <OpinionsMade made={made} judgedId={judgedId} />
    </>
  );
}
