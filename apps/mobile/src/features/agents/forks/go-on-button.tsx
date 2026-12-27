import { t } from '@lingui/core/macro';
import { Split } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

import type { Answer } from './fork-queries';
import { openFork } from './open-fork';

type GoOnButtonProps = { readonly answer: Answer; readonly offered: boolean };

export function GoOnButton({ answer, offered }: GoOnButtonProps) {
  return (
    <Button
      look="outline"
      icon={Split}
      color="$textMuted"
      aria-label={t`Continue from here in a new session`}
      aria-haspopup="dialog"
      disabled={!offered}
      onPress={() => openFork(answer)}
    >
      {t`Continue from here`}
    </Button>
  );
}
