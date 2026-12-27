import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { tsynapseNative } from 'tsynapse-native';

import { TileChoice } from '@/components/tile-choice';

import { isComputer } from '../device-facts';
import { macAddressOf } from '../mac-address';

function suitsTile(device: Device): boolean {
  const { current, hostsHub, belongsToOther } = device;
  return isComputer(device) && !current && !hostsHub && !belongsToOther && !!macAddressOf(device);
}

export function TileRow({ device }: { readonly device: Device }) {
  const { tiles } = tsynapseNative;
  const { id, displayName } = device;
  if (!tiles || !suitsTile(device)) return null;
  return (
    <TileChoice
      tiles={tiles}
      tileName={t`Wake a computer`}
      id={id}
      name={displayName}
      does={t`It wakes ${displayName}`}
      offers={t`Wake ${displayName} from there`}
    />
  );
}
