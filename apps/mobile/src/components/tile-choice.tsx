import { PanelTop } from '@tamagui/lucide-icons';
import { Row, showToast } from '@tsynapse/ui';
import { useState } from 'react';
import type { TileOutcome } from 'tsynapse-native';

export type ChosenTile = {
  readonly chosen: () => string | null;
  readonly choose: (id: string, name: string) => Promise<TileOutcome>;
};

type TileChoiceProps = {
  readonly tiles: ChosenTile;
  readonly tileName: string;
  readonly id: string;
  readonly name: string;
  readonly does: string;
  readonly offers: string;
};

const nextStep = (outcome: Exclude<TileOutcome, 'there'>, tileName: string) =>
  outcome === 'not-added'
    ? `It works once the tile “${tileName}” is in the quick settings.`
    : `Open the quick settings, press the pencil and add the tile “${tileName}”.`;

export function TileChoice({ tiles, tileName, id, name, does, offers }: TileChoiceProps) {
  const [chosen, setChosen] = useState(tiles.chosen);
  const [asking, setAsking] = useState(false);
  const choose = async () => {
    setAsking(true);
    const outcome = await tiles.choose(id, name).catch(() => 'by-hand' as const);
    setAsking(false);
    setChosen(tiles.chosen());
    if (outcome === 'there') return;
    showToast({ title: `The tile is for ${name} now`, message: nextStep(outcome, tileName) });
  };
  return (
    <Row
      title="Tile in the quick settings"
      detail={chosen === id ? does : offers}
      icon={PanelTop}
      busy={asking}
      trailing={null}
      onPress={() => void choose()}
    />
  );
}
