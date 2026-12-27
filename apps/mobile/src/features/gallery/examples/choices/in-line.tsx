import { Bell, LayoutGrid, List } from '@tamagui/lucide-icons';
import { ChoiceGroup, MultiChoiceGroup } from '@tsynapse/ui';
import { Chip } from '@tsynapse/ui/choices/chip';
import { ChipGroup } from '@tsynapse/ui/choices/chip-group';
import { Segments } from '@tsynapse/ui/choices/segments';
import { ToggleButton } from '@tsynapse/ui/choices/toggle-button';
import { useState } from 'react';
import { YStack } from 'tamagui';

import type { SomeExamples } from '../../catalog';
import { InLine, nothingHappens, type ShownProps, State } from '../../example';
import type { MockData } from '../../mock-data';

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
    </YStack>
  );
}

const threeTimes = {
  choices: ['Day', 'Week', 'Month'].map((label, value) => ({ value, label })),
  selected: 0,
};

const mostSegments = 4;

const named = ({ labels }: MockData) => labels.map((label, value) => ({ value, label }));

const looks = [
  { value: 'list', label: 'List', icon: <List size="$icon.standard" color="$textMuted" /> },
  { value: 'grid', label: 'Grid', icon: <LayoutGrid size="$icon.standard" color="$textMuted" /> },
];

function SegmentRows({ data }: ShownProps) {
  const [chosen, setChosen] = useState(0);
  const [look, setLook] = useState('list');
  return (
    <>
      <Segments
        label="Which part"
        choices={named(data).slice(0, mostSegments)}
        selected={chosen}
        onSelect={setChosen}
      />
      <Segments label="How it looks" choices={looks} selected={look} onSelect={setLook} />
    </>
  );
}

const times = [
  { value: 'day', label: 'Day' },
  { value: 'week', label: 'Week', disabled: true },
  { value: 'month', label: 'Month' },
];

function DisabledSegments() {
  return (
    <>
      <Segments label="One is off" choices={times} selected="day" onSelect={nothingHappens} />
      <Segments
        disabled
        label="All are off"
        choices={times}
        selected="day"
        onSelect={nothingHappens}
      />
    </>
  );
}

function BusySegments() {
  return (
    <Segments busy label="Being saved" choices={times} selected="month" onSelect={nothingHappens} />
  );
}

function WrongSegments({ data }: ShownProps) {
  return (
    <Segments
      label="Not right"
      choices={times}
      selected="day"
      error={data.problem}
      onSelect={nothingHappens}
    />
  );
}

function EmptySegments() {
  return (
    <Segments
      label="None of them yet"
      choices={times}
      selected={undefined}
      onSelect={nothingHappens}
    />
  );
}

function ToggleButtons({ data }: ShownProps) {
  const [on, setOn] = useState(true);
  return (
    <InLine>
      <ToggleButton label={data.line} value={on} onChange={setOn} />
      <ToggleButton label="The other way" icon={Bell} value={!on} onChange={(off) => setOn(!off)} />
    </InLine>
  );
}

const both = [true, false];

function DisabledToggleButtons() {
  return (
    <InLine>
      {both.map((on) => (
        <ToggleButton
          key={String(on)}
          disabled
          label="Not now"
          value={on}
          onChange={nothingHappens}
        />
      ))}
    </InLine>
  );
}

function BusyToggleButton() {
  return (
    <InLine>
      <ToggleButton busy label="Being saved" value onChange={nothingHappens} />
    </InLine>
  );
}

function Chips({ data }: ShownProps) {
  const [chosen, setChosen] = useState(true);
  return (
    <InLine>
      <Chip label={data.line} chosen={chosen} onChange={setChosen} />
      <Chip
        label="With an icon"
        icon={<Bell size="$icon.small" color="$textMuted" />}
        chosen={!chosen}
        onChange={(other) => setChosen(!other)}
      />
      <Chip label={data.address} onRemove={nothingHappens} />
    </InLine>
  );
}

function DisabledChips() {
  return (
    <InLine>
      {both.map((on) => (
        <Chip key={String(on)} disabled label="Not now" chosen={on} onChange={nothingHappens} />
      ))}
      <Chip disabled label="It stays" onRemove={nothingHappens} />
    </InLine>
  );
}

function BusyChips() {
  return (
    <InLine>
      <Chip busy chosen label="Being saved" onChange={nothingHappens} />
      <Chip busy label="Being removed" onRemove={nothingHappens} />
    </InLine>
  );
}

function ChipGroups({ data }: ShownProps) {
  const [chosen, setChosen] = useState<readonly number[]>([0]);
  return (
    <ChipGroup label="What is shown" choices={named(data)} selected={chosen} onChange={setChosen} />
  );
}

const kinds = [
  { value: 'pictures', label: 'Pictures' },
  { value: 'films', label: 'Films', disabled: true },
  { value: 'texts', label: 'Texts' },
];

function DisabledChipGroups() {
  return (
    <>
      <ChipGroup
        label="One is off"
        choices={kinds}
        selected={['pictures']}
        onChange={nothingHappens}
      />
      <ChipGroup
        disabled
        label="All are off"
        choices={kinds}
        selected={['pictures']}
        onChange={nothingHappens}
      />
    </>
  );
}

function BusyChipGroup() {
  const choices = kinds.map((kind) => ({ ...kind, busy: kind.value === 'texts' }));
  return (
    <ChipGroup
      label="Being saved"
      choices={choices}
      selected={['texts']}
      onChange={nothingHappens}
    />
  );
}

function WrongChipGroup({ data }: ShownProps) {
  return (
    <ChipGroup
      label="Not right"
      choices={kinds}
      selected={['pictures']}
      error={data.problem}
      onChange={nothingHappens}
    />
  );
}

function EmptyChipGroup() {
  return (
    <ChipGroup label="None of them yet" choices={kinds} selected={[]} onChange={nothingHappens} />
  );
}

export const inLine = {
  Segments: {
    Shown: SegmentRows,
    states: {
      disabled: DisabledSegments,
      busy: BusySegments,
      error: WrongSegments,
      empty: EmptySegments,
    },
  },
  ToggleButton: {
    Shown: ToggleButtons,
    states: {
      disabled: DisabledToggleButtons,
      busy: BusyToggleButton,
      error: 'a button that could not be saved goes back, and a message says why',
      empty: 'it is always pressed or not',
    },
  },
  Chip: {
    Shown: Chips,
    states: {
      disabled: DisabledChips,
      busy: BusyChips,
      error: 'what is wrong belongs to the group of chips',
      empty: 'a chip always stands for something',
    },
  },
  ChipGroup: {
    Shown: ChipGroups,
    states: {
      disabled: DisabledChipGroups,
      busy: BusyChipGroup,
      error: WrongChipGroup,
      empty: EmptyChipGroup,
    },
  },
  ChoiceGroup: {
    Shown: Choices,
    states: {
      disabled: () => (
        <ChoiceGroup {...threeTimes} disabled label="Not now" onSelect={nothingHappens} />
      ),
      busy: () => (
        <ChoiceGroup {...threeTimes} busy label="Being saved" onSelect={nothingHappens} />
      ),
      error: ({ data }) => (
        <ChoiceGroup {...threeTimes} label="Wrong" error={data.problem} onSelect={nothingHappens} />
      ),
      empty: () => (
        <ChoiceGroup
          {...threeTimes}
          label="None of them yet"
          selected={undefined}
          onSelect={nothingHappens}
        />
      ),
    },
  },
} satisfies SomeExamples<'choices'>;
