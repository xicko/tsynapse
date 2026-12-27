import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Row } from '@tsynapse/ui';

import { openSheet } from '@/sheets/open-sheet';

import { wakeResultOf } from '../wake-result';

export function NeedsProgram({ device }: { readonly device: Device }) {
  const { displayName, os } = device;
  const system = os.toLowerCase() === 'windows' ? 'windows' : 'unix';
  const needs = t`It is on. To do this from here, ${displayName} needs tsynapse, which takes one command there.`;
  return (
    <Row
      title={t`Sleep or shut down`}
      detail={[wakeResultOf(device)?.text, needs].filter(Boolean).join(' ')}
      icon="power"
      onPress={() => void openSheet('add-computer-sheet', { system, displayName })}
    />
  );
}
