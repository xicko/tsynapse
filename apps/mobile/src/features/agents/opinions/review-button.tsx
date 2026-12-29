import { t } from '@lingui/core/macro';
import { Scale } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

import { openAskOpinion } from './open-ask-opinion';

type ReviewButtonProps = { readonly sessionId: string; readonly offered: boolean };

export function ReviewButton({ sessionId, offered }: ReviewButtonProps) {
  return (
    <Button
      look="outline"
      icon={Scale}
      aria-haspopup="dialog"
      disabled={!offered}
      onPress={() => openAskOpinion({ sessionId, about: { changes: true } })}
    >
      {t`Let an agent review them`}
    </Button>
  );
}
