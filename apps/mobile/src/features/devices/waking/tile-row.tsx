import type { Device } from '@tsynapse/api';
import { PanelTop } from '@tamagui/lucide-icons';
import { Row, showToast } from '@tsynapse/ui';
import { useState } from 'react';
import { tsynapseNative, type WakeTiles } from 'tsynapse-native';

import { isComputer } from '../device-facts';
import { macAddressOf } from '../mac-address';

const nextStep = 'Add the tile “Wake a computer” to the quick settings.';

function suitsTile(device: Device): boolean {
  const { current, hostsHub, belongsToOther } = device;
  return isComputer(device) && !current && !hostsHub && !belongsToOther && !!macAddressOf(device);
}

function ChoiceRow({ device, tiles }: { readonly device: Device; readonly tiles: WakeTiles }) {
  const { id, displayName } = device;
  const [chosen, setChosen] = useState(tiles.chosen);
  const [asking, setAsking] = useState(false);
  const choose = async () => {
    setAsking(true);
    const outcome = await tiles.choose(id, displayName).catch(() => 'by-hand' as const);
    setAsking(false);
    setChosen(tiles.chosen());
    if (outcome === 'there') return;
    showToast({ title: `The tile is for ${displayName} now`, message: nextStep });
  };
  return (
    <Row
      title="Tile in the quick settings"
      detail={chosen === id ? `It wakes ${displayName}` : `Wake ${displayName} from there`}
      icon={PanelTop}
      busy={asking}
      trailing={null}
      onPress={() => void choose()}
    />
  );
}

export function TileRow({ device }: { readonly device: Device }) {
  const { tiles } = tsynapseNative;
  return tiles && suitsTile(device) ? <ChoiceRow device={device} tiles={tiles} /> : null;
}
