import {
  ChoiceGroup,
  FieldNote,
  Group,
  MultiChoiceGroup,
  SearchField,
  Slider,
  SwitchRow,
  TextField,
  ToggleTrack,
} from '@tsynapse/ui';
import { useState } from 'react';
import { XStack, YStack } from 'tamagui';

import { explains } from '@/explained/explained-sheet';

import { State, type ShownProps, type SpecimenGroup } from '../specimen';

function TextFields({ data }: ShownProps) {
  const [text, setText] = useState(data.address);
  const [label = ''] = data.labels;
  return (
    <YStack gap="$4">
      <TextField label={label} hint={data.line} value={text} onChangeText={setText} />
      <TextField label="Empty" placeholder={data.line} value="" onChangeText={setText} />
      <TextField label="Wrong" error={data.problem} value={text} onChangeText={setText} />
      <TextField label="Disabled" disabled value={text} onChangeText={setText} />
    </YStack>
  );
}

function SearchFields({ data }: ShownProps) {
  const [text, setText] = useState(data.address);
  return (
    <YStack gap="$3">
      <SearchField label="Search" value="" onChange={setText} />
      <SearchField label="Search what is typed" value={text} onChange={setText} />
      <SearchField busy label="Searching" value={text} onChange={setText} />
      <SearchField disabled label="Search, not now" value={text} onChange={setText} />
    </YStack>
  );
}

function Choices({ data }: ShownProps) {
  const choices = data.labels.map((label, value) => ({ value, label }));
  const [one, setOne] = useState(0);
  const [several, setSeveral] = useState<readonly number[]>([0, 1]);
  return (
    <YStack gap="$4">
      <State name="one of them">
        <ChoiceGroup label={data.line} choices={choices} selected={one} onSelect={setOne} />
      </State>
      <State name="several of them">
        <MultiChoiceGroup
          label="Several"
          hint={data.text.slice(0, 160)}
          choices={choices}
          selected={several}
          onChange={setSeveral}
        />
      </State>
      <State name="busy, disabled, and with a problem">
        <ChoiceGroup label="Busy" choices={choices} busy selected={one} onSelect={setOne} />
        <ChoiceGroup label="Disabled" choices={choices} disabled selected={one} onSelect={setOne} />
        <ChoiceGroup
          label="Wrong"
          choices={choices}
          error={data.problem}
          selected={undefined}
          onSelect={setOne}
        />
      </State>
    </YStack>
  );
}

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

function Notes({ data }: ShownProps) {
  return (
    <YStack>
      <FieldNote hint={data.text} />
      <FieldNote error={data.problem} />
    </YStack>
  );
}

export const fields: SpecimenGroup = {
  title: 'Fields and choices',
  specimens: [
    { name: 'TextField', Shown: TextFields },
    { name: 'SearchField', Shown: SearchFields },
    { name: 'ChoiceGroup', also: ['MultiChoiceGroup'], Shown: Choices },
    { name: 'SwitchRow', Shown: Switches },
    { name: 'ToggleTrack', Shown: Tracks },
    { name: 'Slider', Shown: Sliders },
    { name: 'FieldNote', Shown: Notes },
  ],
};
