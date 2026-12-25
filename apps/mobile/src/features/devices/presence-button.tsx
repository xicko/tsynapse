import type { Device } from '@tsynapse/api';
import { House } from '@tamagui/lucide-icons';
import { Button, FadeIn } from '@tsynapse/ui';
import { SheetManager } from 'react-native-actions-sheet';

import { phonesOf, stateNames, usePresence } from './presence';

type PresenceButtonProps = { readonly devices: readonly Device[] };

export function PresenceButton({ devices }: PresenceButtonProps) {
  const { data: presence } = usePresence();
  if (!presence || phonesOf(devices).length === 0) return null;
  const name = stateNames[presence.state];
  return (
    <FadeIn>
      <Button
        look="ghost"
        height={44}
        px="$2"
        icon={House}
        aria-label={`You: ${name}. Show more`}
        onPress={() => void SheetManager.show('presence-sheet')}
      >
        {name}
      </Button>
    </FadeIn>
  );
}
