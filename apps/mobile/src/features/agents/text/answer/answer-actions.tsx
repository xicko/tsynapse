import { Reveal } from '@tsynapse/ui';
import { useState } from 'react';
import { XStack } from 'tamagui';

import type { AnswerPlace } from '../../forks/answer-forks';
import { GoOnButton } from '../../forks/go-on-button';
import { AskOpinionButton } from '../../opinions/ask-opinion-button';

type AnswerActionsProps = {
  readonly answer: AnswerPlace;
  readonly mayAsk: boolean;
  readonly live: boolean;
  readonly inGap: '$0' | '$3';
};

function useOnceOffered(offered: boolean): boolean {
  const [wasOffered, setWasOffered] = useState(offered);
  if (offered && !wasOffered) setWasOffered(true);
  return wasOffered;
}

export function AnswerActions({ answer, mayAsk, live, inGap }: AnswerActionsProps) {
  const { sessionId, sequence, canGoOn, isNewest } = answer;
  const goesOn = canGoOn && !live;
  const asks = isNewest && mayAsk && !live;
  const wentOn = useOnceOffered(goesOn);
  const asked = useOnceOffered(asks);
  return (
    <Reveal open={wentOn || asked} inGap={inGap}>
      <XStack items="flex-start" flexWrap="wrap" gap="$2">
        {wentOn ? <GoOnButton answer={{ sessionId, sequence }} offered={goesOn} /> : null}
        {asked ? (
          <AskOpinionButton judged={{ sessionId, about: { sequence } }} offered={asks} />
        ) : null}
      </XStack>
    </Reveal>
  );
}
