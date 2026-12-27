import { Laptop } from '@tamagui/lucide-icons';
import { Group, type ColorName } from '@tsynapse/ui';
import { Checkbox } from '@tsynapse/ui/choices/checkbox';
import { ChoiceList } from '@tsynapse/ui/choices/choice-list';
import { ColorSpots } from '@tsynapse/ui/choices/color-spots';
import { Radio, RadioGroup } from '@tsynapse/ui/choices/radio';
import { RadioTile } from '@tsynapse/ui/choices/radio-tile';
import { useState } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { TileChoice } from '@/components/tile-choice';
import { colorChoices } from '@/theme/theme-store';

import type { SomeExamples } from '../../catalog';
import { nothingHappens, type ShownProps } from '../../example';
import type { MockData } from '../../mock-data';

const noTile = {
  chosen: () => null,
  choose: () => Promise.resolve('there' as const),
};

function TileChoices({ data }: ShownProps) {
  const [first] = data.items;
  return (
    <Group>
      <TileChoice
        tiles={noTile}
        tileName={first?.title ?? ''}
        id="example"
        name={first?.title ?? ''}
        does={data.line}
        offers={data.text}
      />
    </Group>
  );
}

function Checkboxes({ data }: ShownProps) {
  const [chosen, setChosen] = useState<readonly string[]>(['0']);
  const keys = data.items.map(({ key }) => key);
  const all = chosen.length === keys.length || (chosen.length > 0 && 'some');
  return (
    <YStack role="group" aria-label="Which computers">
      <Checkbox label="All of them" value={all} onChange={(on) => setChosen(on ? keys : [])} />
      {data.items.map(({ key, title, detail }) => (
        <Checkbox
          key={key}
          label={title}
          explanation={detail}
          value={chosen.includes(key)}
          onChange={(on) =>
            setChosen(on ? [...chosen, key] : chosen.filter((other) => other !== key))
          }
        >
          <Laptop size="$icon.standard" color="$textMuted" />
        </Checkbox>
      ))}
      <Checkbox code label="~/projects/notes" value={false} onChange={nothingHappens} />
    </YStack>
  );
}

const everyValue = [true, 'some', false] as const;

function DisabledCheckboxes() {
  return everyValue.map((value) => (
    <Checkbox
      key={String(value)}
      disabled
      label="Not now"
      value={value}
      onChange={nothingHappens}
    />
  ));
}

function BusyCheckbox() {
  return <Checkbox busy label="Being saved" value onChange={nothingHappens} />;
}

function WrongCheckbox({ data }: ShownProps) {
  return <Checkbox label={data.line} value error={data.problem} onChange={nothingHappens} />;
}

function Radios({ data }: ShownProps) {
  const [chosen, setChosen] = useState('first');
  return (
    <RadioGroup label="When it begins" selected={chosen} onSelect={setChosen}>
      <YStack>
        <Radio value="first" label={data.line} />
        <Radio value="second" label="Tomorrow" explanation={data.text} />
      </YStack>
    </RadioGroup>
  );
}

function DisabledRadio() {
  return (
    <RadioGroup label="One is off" selected="on" onSelect={nothingHappens}>
      <YStack>
        <Radio value="on" label="This one can be chosen" />
        <Radio disabled value="off" label="This one cannot" />
      </YStack>
    </RadioGroup>
  );
}

function BusyRadio() {
  return (
    <RadioGroup busy label="Being saved" selected="now" onSelect={nothingHappens}>
      <YStack>
        <Radio busy value="now" label="Now" />
        <Radio busy value="later" label="Later" />
      </YStack>
    </RadioGroup>
  );
}

function WrongRadio({ data }: ShownProps) {
  return (
    <RadioGroup label="Not right" selected="now" error={data.problem} onSelect={nothingHappens}>
      <YStack>
        <Radio value="now" label="Now" />
        <Radio value="later" label="Later" />
      </YStack>
    </RadioGroup>
  );
}

type TilesProps = {
  readonly label: string;
  readonly names: readonly string[];
  readonly detail?: string;
  readonly busy?: boolean;
  readonly disabled?: boolean;
  readonly error?: string;
};

function TileRow({ label, names, detail, busy = false, ...group }: TilesProps) {
  const [chosen, setChosen] = useState(0);
  return (
    <RadioGroup {...group} label={label} busy={busy} selected={chosen} onSelect={setChosen}>
      <XStack flexWrap="wrap">
        {names.map((name, value) => (
          <View key={value} width="25%" p="$0.5">
            <RadioTile value={value} label={name} detail={detail} busy={busy}>
              <Laptop size="$icon.large" color="$textMuted" />
            </RadioTile>
          </View>
        ))}
      </XStack>
    </RadioGroup>
  );
}

const fewTiles = ['Cat', 'Fox', 'Owl'];

type SpotsProps = Pick<TilesProps, 'label' | 'disabled' | 'error'>;

function Spots(group: SpotsProps) {
  const [chosen, setChosen] = useState<ColorName>('teal');
  return <ColorSpots {...group} choices={colorChoices} selected={chosen} onSelect={setChosen} />;
}

const listed = ({ items }: MockData) =>
  items.map(({ key, title, detail }) => ({ value: key, label: title, explanation: detail }));

function Lists({ data }: ShownProps) {
  const [chosen, setChosen] = useState('0');
  return (
    <ChoiceList
      label="Which computer"
      hint={data.line}
      choices={listed(data)}
      selected={chosen}
      onSelect={setChosen}
    />
  );
}

const few = [
  { value: 'one', label: 'The first' },
  { value: 'two', label: 'The second', disabled: true },
  { value: 'three', label: 'The third' },
];

function DisabledLists() {
  return (
    <>
      <ChoiceList label="One is off" choices={few} selected="one" onSelect={nothingHappens} />
      <ChoiceList
        disabled
        label="All are off"
        choices={few}
        selected="one"
        onSelect={nothingHappens}
      />
    </>
  );
}

function BusyList() {
  return (
    <ChoiceList busy label="Being saved" choices={few} selected="three" onSelect={nothingHappens} />
  );
}

function WrongList({ data }: ShownProps) {
  return (
    <ChoiceList
      label="Not right"
      choices={few}
      selected="one"
      error={data.problem}
      onSelect={nothingHappens}
    />
  );
}

function EmptyList() {
  return (
    <ChoiceList
      label="None of them yet"
      choices={few}
      selected={undefined}
      onSelect={nothingHappens}
    />
  );
}

export const inRows = {
  Checkbox: {
    Shown: Checkboxes,
    states: {
      disabled: DisabledCheckboxes,
      busy: BusyCheckbox,
      error: WrongCheckbox,
      empty: 'it is always chosen, not chosen, or chosen in part',
    },
  },
  Radio: {
    Shown: Radios,
    states: {
      disabled: DisabledRadio,
      busy: BusyRadio,
      error: WrongRadio,
      empty: 'a radio button always stands for one value',
    },
  },
  RadioTile: {
    Shown: ({ data }) => <TileRow label="Which picture" names={data.labels} detail={data.line} />,
    states: {
      disabled: () => <TileRow disabled label="All are off" names={fewTiles} />,
      busy: () => <TileRow busy label="Being saved" names={fewTiles} />,
      error: ({ data }) => <TileRow label="Not right" names={fewTiles} error={data.problem} />,
      empty: 'a tile always stands for one value',
    },
  },
  ColorSpots: {
    Shown: () => <Spots label="Which color" />,
    states: {
      disabled: () => <Spots disabled label="All are off" />,
      busy: 'a color is there at once',
      error: ({ data }) => <Spots label="Not right" error={data.problem} />,
      empty: 'a spot always stands for one color',
    },
  },
  ChoiceList: {
    Shown: Lists,
    states: { disabled: DisabledLists, busy: BusyList, error: WrongList, empty: EmptyList },
  },
  TileChoice: {
    Shown: TileChoices,
    states: {
      disabled: 'where it cannot be used it is not there',
      busy: 'it waits only while the phone asks',
      error: 'a message says how to add the tile by hand',
      empty: 'it always names one computer',
    },
  },
} satisfies SomeExamples<'choices'>;
