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
      <SwitchRow label="Saving" icon="refresh" value={isOn} saving onChange={setOn} />
      <SwitchRow label="Disabled" icon="lock" value={isOn} disabled onChange={setOn} />
      <SwitchRow
        label="Wrong"
        icon="problem"
        problem={data.problem}
        value={isOn}
        onChange={setOn}
      />
      <SwitchRow
        label="Wrong, with more to read"
        icon="info"
        problem={data.problem}
        value={isOn}
        onInfo={explains('connection')}
        onChange={setOn}
      />
      <SwitchRow label="Not known" icon="question" value={undefined} onChange={setOn} />
    </Group>
  );
}

function Tracks() {
  return (
    <XStack gap="$3">
      <ToggleTrack on />
      <ToggleTrack on={false} />
      <ToggleTrack on busy />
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
      <Slider
        label="At its end"
        error={data.problem}
        value={100}
        shown="100%"
        step={5}
        onChoose={setValue}
      />
      <Slider
        disabled
        label="Not now"
        value={start}
        shown={`${start}%`}
        step={5}
        onChoose={setValue}
      />
    </YStack>
  );
}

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
  SwitchRow: { Shown: Switches },
  ToggleTrack: { Shown: Tracks },
  Slider: { Shown: Sliders },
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
