import { t } from '@lingui/core/macro';
import { Button } from '@tsynapse/ui';

import { openAskOpinion } from './open-ask-opinion';

type ReviewButtonProps = { readonly sessionId: string; readonly offered: boolean };

export function ReviewButton({ sessionId, offered }: ReviewButtonProps) {
  return (
    <Button
      look="outline"
      aria-label={t`Let an agent review them`}
      aria-haspopup="dialog"
      disabled={!offered}
      onPress={() => openAskOpinion({ sessionId, about: { changes: true } })}
    >
      {t`Review…`}
    </Button>
  );
}
