import { Group, Slider, SwitchRow, ToggleTrack } from '@tsynapse/ui';
import { Switch } from '@tsynapse/ui/choices/switch';
import { RangeSlider } from '@tsynapse/ui/fields/range-slider';
import { useState } from 'react';
import { XStack, YStack } from 'tamagui';

import { explains } from '@/explained/explained-sheet';

import type { SomeExamples } from '../../catalog';
import { InLine, nothingHappens, type ShownProps } from '../../example';

function Switches({ data }: ShownProps) {
  const [isOn, setOn] = useState(true);
  return (
    <Group>
      {data.items.slice(0, 6).map(({ key, title, detail }, index) => (
        <SwitchRow
          key={key}
          label={title}
          icon="notifications"
          hint={detail}
          value={isOn}
          onInfo={index < 2 ? explains('connection') : undefined}
          onChange={setOn}
        />
      ))}
      <SwitchRow label="Off" icon="power" value={false} onChange={setOn} />
    </Group>
  );
}

function WrongSwitches({ data }: ShownProps) {
  return (
    <Group>
      <SwitchRow
        label="Wrong"
        icon="problem"
        problem={data.problem}
        value
        onChange={nothingHappens}
      />
      <SwitchRow
        label="Wrong, with more to read"
        icon="info"
        problem={data.problem}
        value
        onInfo={explains('connection')}
        onChange={nothingHappens}
      />
    </Group>
  );
}

function Tracks() {
  return (
    <XStack gap="$3">
      <ToggleTrack on />
      <ToggleTrack on={false} />
    </XStack>
  );
}

function Sliders({ data }: ShownProps) {
  const start = Math.min(100, Math.round(data.share * 100));
  const [value, setValue] = useState(start);
  return (
    <YStack gap="$3">
      <Slider label="Limit" value={value} shown={`${value}%`} step={5} onChoose={setValue} />
      <Slider
        label={data.line}
        hint={data.line}
        value={0}
        shown="0%"
        step={5}
        onChoose={setValue}
      />
    </YStack>
  );
}

const atItsEnd = { value: 100, shown: '100%', step: 5 };

function BareSwitches({ data }: ShownProps) {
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

const hourInWords = (hour: number) => `${String(hour).padStart(2, '0')}:00`;

const wholeDay = { least: 0, most: 24, step: 1, inWords: hourInWords } as const;

const workingHours = [9, 17] as const;

function Spans({ data }: ShownProps) {
  const [hours, setHours] = useState<readonly [number, number]>(workingHours);
  return (
    <RangeSlider
      {...wholeDay}
      label={data.line}
      hint={data.line}
      value={hours}
      onChoose={setHours}
    />
  );
}

export const onAndOff = {
  Switch: {
    Shown: BareSwitches,
    states: {
      disabled: DisabledSwitches,
      busy: BusySwitches,
      error: 'a switch that could not be saved goes back, and a message says why',
      empty: 'it is always on or off',
    },
  },
  SwitchRow: {
    Shown: Switches,
    states: {
      disabled: () => (
        <Group>
          <SwitchRow disabled label="Not now" icon="lock" value onChange={nothingHappens} />
        </Group>
      ),
      busy: () => (
        <Group>
          <SwitchRow saving label="Being saved" icon="refresh" value onChange={nothingHappens} />
        </Group>
      ),
      error: WrongSwitches,
      empty: () => (
        <Group>
          <SwitchRow
            label="Not known"
            icon="question"
            value={undefined}
            onChange={nothingHappens}
          />
        </Group>
      ),
    },
  },
  ToggleTrack: {
    Shown: Tracks,
    states: {
      disabled: 'the row around it is paler',
      busy: () => <ToggleTrack on busy />,
      error: 'the row around it says what went wrong',
      empty: 'it is always on or off',
    },
  },
  Slider: {
    Shown: Sliders,
    states: {
      disabled: () => <Slider {...atItsEnd} disabled label="Not now" onChoose={nothingHappens} />,
      busy: 'what it changes shows the wait',
      error: ({ data }) => (
        <Slider {...atItsEnd} label="At its end" error={data.problem} onChoose={nothingHappens} />
      ),
      empty: 'it always stands on one value',
    },
  },
  RangeSlider: {
    Shown: Spans,
    states: {
      disabled: () => (
        <RangeSlider
          {...wholeDay}
          disabled
          label="Not now"
          value={workingHours}
          onChoose={nothingHappens}
        />
      ),
      busy: 'what it changes shows the wait',
      error: ({ data }) => (
        <RangeSlider
          {...wholeDay}
          label="Wrong"
          error={data.problem}
          value={workingHours}
          onChoose={nothingHappens}
        />
      ),
      empty: 'a span always has two ends',
    },
  },
} satisfies SomeExamples<'choices'>;
