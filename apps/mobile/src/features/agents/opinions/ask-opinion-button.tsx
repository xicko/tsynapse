import { Scale } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

import { openAskOpinion } from './open-ask-opinion';
import type { Judged } from './opinion-queries';

type AskOpinionButtonProps = { readonly judged: Judged; readonly offered: boolean };

export function AskOpinionButton({ judged, offered }: AskOpinionButtonProps) {
  return (
    <Button
      look="outline"
      icon={Scale}
      color="$textMuted"
      aria-label="Ask the other one for a second opinion"
      aria-haspopup="dialog"
      disabled={!offered}
      onPress={() => openAskOpinion(judged)}
    >
      Ask the other one
    </Button>
  );
}
