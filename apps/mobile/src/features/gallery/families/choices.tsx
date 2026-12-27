import { Switch } from '@tsynapse/ui/choices/switch';
import { useState } from 'react';

import { InLine, nothingHappens, type Family, type ShownProps } from '../specimen';

import { chip, chipGroup, segments, toggleButton } from './choices-in-line';
import { checkbox, choiceList, colorSpots, radio, radioTile } from './choices-in-rows';

function Switches({ data }: ShownProps) {
  const [on, setOn] = useState(true);
  return (
    <InLine>
      <Switch label={data.line} value={on} onChange={setOn} />
      <Switch label="The other way" value={!on} onChange={(other) => setOn(!other)} />
    </InLine>
  );
}

const both = [true, false];

function DisabledSwitches() {
  return (
    <InLine>
      {both.map((on) => (
        <Switch key={String(on)} disabled label="Not now" value={on} onChange={nothingHappens} />
      ))}
    </InLine>
  );
}

function BusySwitches() {
  return (
    <InLine>
      {both.map((on) => (
        <Switch key={String(on)} busy label="Being saved" value={on} onChange={nothingHappens} />
      ))}
    </InLine>
  );
}

export const choices: Family = {
  title: 'Choosing',
  folder: 'choices',
  specimens: [
    {
      name: 'Switch',
      Shown: Switches,
      states: {
        disabled: DisabledSwitches,
        busy: BusySwitches,
        error: 'a switch that could not be saved goes back, and a message says why',
        empty: 'it is always on or off',
      },
    },
    checkbox,
    radio,
    radioTile,
    colorSpots,
    choiceList,
    segments,
    toggleButton,
    chip,
    chipGroup,
  ],
};
