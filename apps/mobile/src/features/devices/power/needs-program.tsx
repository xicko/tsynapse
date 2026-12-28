import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Row } from '@tsynapse/ui';

import { openSheet } from '@/sheets/open-sheet';

import { wakeResultOf } from '../wake-result';

type NeedsProgramProps = { readonly device: Device };

function addTsynapse({ displayName, os }: Device): void {
  const system = os.toLowerCase() === 'windows' ? 'windows' : 'unix';
  void openSheet('add-computer-sheet', { system, displayName });
}

export function MoreWithProgram({ device }: NeedsProgramProps) {
  return (
    <Row
      title={t`Terminals, agents and files`}
      detail={t`Need tsynapse, one command there`}
      icon="shell"
      onPress={() => addTsynapse(device)}
    />
  );
}

export function NeedsProgram({ device }: NeedsProgramProps) {
  const { displayName } = device;
  const needs = t`It is on. To do this from here, ${displayName} needs tsynapse, which takes one command there.`;
  return (
    <Row
      title={t`Sleep or shut down`}
      detail={[wakeResultOf(device)?.text, needs].filter(Boolean).join(' ')}
      icon="power"
      onPress={() => addTsynapse(device)}
    />
  );
}
