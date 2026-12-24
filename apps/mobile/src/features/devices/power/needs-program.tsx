import type { Device } from '@tsynapse/api';
import { Power } from '@tamagui/lucide-icons';
import { Row } from '@tsynapse/ui';
import { SheetManager } from 'react-native-actions-sheet';

import { wakeResultOf } from '../wake-result';

export function NeedsProgram({ device }: { readonly device: Device }) {
  const { displayName, os } = device;
  const system = os.toLowerCase() === 'windows' ? 'windows' : 'unix';
  const needs = `It is on. To do this from here, ${displayName} needs tsynapse, which takes one command there.`;
  return (
    <Row
      title="Shut down, restart, sleep or lock"
      detail={[wakeResultOf(device)?.text, needs].filter(Boolean).join(' ')}
      icon={Power}
      onPress={() =>
        void SheetManager.show('add-computer-sheet', { payload: { system, displayName } })
      }
    />
  );
}
