import type { QuietAction } from '@tsynapse/ui/content/quiet-actions';
import { useState } from 'react';

import type { AnswerPlace } from '../../forks/answer-forks';
import { goOnFrom } from '../../forks/go-on-action';
import { askOpinionOn } from '../../opinions/ask-opinion-action';
import { rewindTo } from '../../rewind/rewind-action';
import { useRewindAfter } from '../../rewind/rewinds';

type Offers = { readonly mayAsk: boolean; readonly live: boolean };

function useOnceOffered(offered: boolean): boolean {
  const [wasOffered, setWasOffered] = useState(offered);
  if (offered && !wasOffered) setWasOffered(true);
  return wasOffered;
}

export function useAnswerActions(
  answer: AnswerPlace | undefined,
  { mayAsk, live }: Offers,
): readonly QuietAction[] {
  const goesOn = answer?.canGoOn === true && !live;
  const asks = answer?.isNewest === true && mayAsk && !live;
  const wentOn = useOnceOffered(goesOn);
  const asked = useOnceOffered(asks);
  const rewind = useRewindAfter(answer?.sequence);
  if (!answer) return [];
  const { sessionId, sequence } = answer;
  return [
    ...(wentOn ? [goOnFrom({ sessionId, sequence }, goesOn)] : []),
    ...(rewind ? [rewindTo(rewind)] : []),
    ...(asked ? [{ ...askOpinionOn({ sessionId, about: { sequence } }, asks), inMenu: true }] : []),
  ];
}
