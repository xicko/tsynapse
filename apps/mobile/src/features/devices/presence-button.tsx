import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { House } from '@tamagui/lucide-icons';
import { Button, FadeIn } from '@tsynapse/ui';

import { openSheet } from '@/sheets/open-sheet';

import { useTellMissing } from '@/queries/missing-parts';

import { phonesOf, stateNames, usePresence } from './presence';

type PresenceButtonProps = { readonly devices: readonly Device[] };

export function PresenceButton({ devices }: PresenceButtonProps) {
  const query = usePresence();
  const { data: presence } = query;
  useTellMissing(query, t`whether you are at home`);
  if (!presence || phonesOf(devices).length === 0) return null;
  const name = stateNames[presence.state];
  return (
    <FadeIn>
      <Button
        look="ghost"
        height="$true"
        px="$2"
        icon={House}
        aria-label={t`You: ${name}. Show more`}
        onPress={() => void openSheet('presence-sheet')}
      >
        {name}
      </Button>
    </FadeIn>
  );
}
