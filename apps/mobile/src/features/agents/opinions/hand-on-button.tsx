import { t } from '@lingui/core/macro';
import { Send } from '@tamagui/lucide-icons';
import type { AgentOpinion } from '@tsynapse/api';
import { Button } from '@tsynapse/ui';

import { Failure } from '@/components/failure';

import { useSendMessage } from '../sessions/session-queries';
import { asQuote } from '../text/quote/quotable';

const request =
  'Another agent reviewed your changes. Repair what is right, and say which points are not.';

const nothingMore = () => undefined;

type HandOnButtonProps = { readonly opinion: AgentOpinion; readonly judgedId: string };

export function HandOnButton({ opinion, judgedId }: HandOnButtonProps) {
  const { sessionId, text = '' } = opinion;
  const message = useSendMessage(judgedId, nothingMore);
  return (
    <>
      <Button
        icon={Send}
        busy={message.isPending}
        disabled={message.isSuccess}
        onPress={() =>
          message.mutate({
            text: `${request}\n\n${asQuote(text).trimEnd()}`,
            attachments: [],
            comments: [],
            key: `review-${sessionId}`,
          })
        }
      >
        {message.isSuccess ? t`Handed on` : t`Let the agent repair it`}
      </Button>
      <Failure what={t`Not handed on`} error={message.error} />
    </>
  );
}
