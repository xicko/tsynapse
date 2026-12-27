import { ArrowUp, Send } from '@tamagui/lucide-icons';
import { Button, IconButton, scale, Text } from '@tsynapse/ui';
import { CodeField } from '@tsynapse/ui/fields/code-field';
import { Combobox } from '@tsynapse/ui/fields/combobox';
import { ComboboxOfSeveral } from '@tsynapse/ui/fields/combobox-of-several';
import { FieldWithEnd } from '@tsynapse/ui/fields/field-with-end';
import { NumberField } from '@tsynapse/ui/fields/number-field';
import { RangeSlider } from '@tsynapse/ui/fields/range-slider';
import { SearchLine } from '@tsynapse/ui/fields/search-line';
import { SecretField } from '@tsynapse/ui/fields/secret-field';
import { SelectField } from '@tsynapse/ui/fields/select-field';
import { TextBox } from '@tsynapse/ui/fields/text-box';
import { useState } from 'react';
import { View, YStack } from 'tamagui';

import type { MockData } from '../mock-data';
import { nothingHappens, type Family, type ShownProps } from '../specimen';

const threeLines = scale.size[11];
const tallest = 160;

function Boxes({ data }: ShownProps) {
  const [text, setText] = useState(data.text);
  const [label = ''] = data.labels;
  return (
    <TextBox
      label={label}
      hint={data.line}
      value={text}
      onChangeText={setText}
      minH={threeLines}
      tallest={tallest}
    />
  );
}

function WithEnds({ data }: ShownProps) {
  const [line, setLine] = useState(data.address);
  const [text, setText] = useState(data.text);
  return (
    <YStack gap="$4">
      <FieldWithEnd
        label="One line"
        hint={data.line}
        value={line}
        onChangeText={setLine}
        onSubmit={nothingHappens}
        end={<IconButton label="Send the line" icon={Send} onPress={nothingHappens} />}
      />
      <FieldWithEnd
        label="Several lines"
        value={text}
        onChangeText={setText}
        tallest={tallest}
        onSubmit={nothingHappens}
        end={<Button onPress={nothingHappens}>Send</Button>}
      />
    </YStack>
  );
}

function SecretFields({ data }: ShownProps) {
  const [secret, setSecret] = useState(data.address);
  return <SecretField label="Password" hint={data.line} value={secret} onChangeText={setSecret} />;
}

function Numbers({ data }: ShownProps) {
  const [count, setCount] = useState<number | undefined>(data.count);
  const [size, setSize] = useState<number | undefined>(1.5);
  return (
    <YStack gap="$4">
      <NumberField label={data.line} hint={data.line} value={count} onChange={setCount} />
      <NumberField
        label="Largest file"
        unit="GB"
        least={0.5}
        most={64}
        step={0.5}
        value={size}
        onChange={setSize}
      />
    </YStack>
  );
}

function Codes({ data }: ShownProps) {
  const [code, setCode] = useState(String(data.count));
  return <CodeField label="Code" hint={data.line} value={code} onChange={setCode} />;
}

function Lines({ data }: ShownProps) {
  const [typed, setTyped] = useState('');
  return (
    <View bg="$raised">
      <SearchLine
        label={data.line}
        value={typed}
        listId={shownBelow}
        pointedAt={undefined}
        onChange={setTyped}
      />
      <Text id={shownBelow} p="$4" color="$textMuted">
        {data.line}
      </Text>
    </View>
  );
}

const shownBelow = 'found-in-the-gallery';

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

const offeredIn = ({ items }: MockData) =>
  items.map(({ key, title, detail }) => ({ value: key, label: title, detail }));

const neverLoads = () => Promise.reject(new Error('Not in the gallery'));

function Selects({ data }: ShownProps) {
  const [chosen, setChosen] = useState('0');
  return (
    <SelectField
      label={data.line}
      hint={data.line}
      value={chosen}
      offers={offeredIn(data)}
      onChange={setChosen}
    />
  );
}

function Comboboxes({ data }: ShownProps) {
  const [chosen, setChosen] = useState<string | undefined>('0');
  return (
    <YStack gap="$4">
      <Combobox
        canBeEmpty
        label="Computer"
        hint={data.line}
        value={chosen}
        choices={offeredIn(data)}
        onChange={setChosen}
      />
      <Combobox
        label="A list that does not load"
        value={undefined}
        choices={neverLoads}
        onChange={nothingHappens}
      />
    </YStack>
  );
}

function SeveralAtOnce({ data }: ShownProps) {
  const [chosen, setChosen] = useState<readonly string[]>(['0']);
  return (
    <ComboboxOfSeveral
      label="Computers"
      hint={data.line}
      values={chosen}
      choices={offeredIn(data)}
      onChange={setChosen}
    />
  );
}

const someCode = '481920';

const whatHoldsIt = 'the button that saves it shows the wait';

export const fields: Family = {
  title: 'Typing',
  folder: 'fields',
  specimens: [
    {
      name: 'TextBox',
      Shown: Boxes,
      states: {
        disabled: ({ data }) => (
          <TextBox disabled label="Not now" value={data.line} minH={threeLines} />
        ),
        busy: whatHoldsIt,
        error: ({ data }) => (
          <TextBox label="Wrong" error={data.problem} value={data.line} minH={threeLines} />
        ),
        empty: ({ data }) => (
          <TextBox label="Nothing yet" placeholder={data.line} value="" minH={threeLines} />
        ),
      },
    },
    {
      name: 'FieldWithEnd',
      Shown: WithEnds,
      states: {
        disabled: ({ data }) => (
          <FieldWithEnd
            disabled
            label="Not now"
            value={data.line}
            onSubmit={nothingHappens}
            end={<IconButton disabled label="Send, not now" icon={ArrowUp} />}
          />
        ),
        busy: ({ data }) => (
          <FieldWithEnd
            label="On its way"
            value={data.line}
            onSubmit={nothingHappens}
            end={<IconButton busy label="Being sent" icon={ArrowUp} />}
          />
        ),
        error: ({ data }) => (
          <FieldWithEnd
            label="Wrong"
            error={data.problem}
            value={data.line}
            onSubmit={nothingHappens}
            end={<IconButton label="Send again" icon={ArrowUp} />}
          />
        ),
        empty: ({ data }) => (
          <FieldWithEnd
            label="Nothing yet"
            placeholder={data.line}
            value=""
            onSubmit={nothingHappens}
            end={<Button disabled>Send</Button>}
          />
        ),
      },
    },
    {
      name: 'SecretField',
      Shown: SecretFields,
      states: {
        disabled: ({ data }) => <SecretField disabled label="Not now" value={data.line} />,
        busy: whatHoldsIt,
        error: ({ data }) => <SecretField label="Wrong" error={data.problem} value={data.line} />,
        empty: () => <SecretField label="Nothing yet" value="" />,
      },
    },
    {
      name: 'NumberField',
      Shown: Numbers,
      states: {
        disabled: ({ data }) => (
          <NumberField disabled label="Not now" value={data.count} onChange={nothingHappens} />
        ),
        busy: ({ data }) => (
          <NumberField busy label="Being saved" value={data.count} onChange={nothingHappens} />
        ),
        error: ({ data }) => (
          <NumberField
            label="Wrong"
            error={data.problem}
            value={data.count}
            onChange={nothingHappens}
          />
        ),
        empty: () => (
          <NumberField
            canBeEmpty
            label="Nothing yet"
            value={undefined}
            least={1}
            most={31}
            onChange={nothingHappens}
          />
        ),
      },
    },
    {
      name: 'CodeField',
      Shown: Codes,
      states: {
        disabled: () => (
          <CodeField disabled label="Not now" value={someCode} onChange={nothingHappens} />
        ),
        busy: whatHoldsIt,
        error: ({ data }) => (
          <CodeField
            label="Wrong"
            error={data.problem}
            value={someCode}
            onChange={nothingHappens}
          />
        ),
        empty: () => <CodeField label="Nothing yet" value="" onChange={nothingHappens} />,
      },
    },
    {
      name: 'SelectField',
      Shown: Selects,
      states: {
        disabled: ({ data }) => (
          <SelectField
            disabled
            label="Not now"
            value={'0'}
            offers={offeredIn(data)}
            onChange={nothingHappens}
          />
        ),
        busy: ({ data }) => (
          <SelectField
            busy
            label="Being saved"
            value={'0'}
            offers={offeredIn(data)}
            onChange={nothingHappens}
          />
        ),
        error: ({ data }) => (
          <SelectField
            label="Wrong"
            error={data.problem}
            value={'0'}
            offers={offeredIn(data)}
            onChange={nothingHappens}
          />
        ),
        empty: ({ data }) => (
          <SelectField
            label="Nothing yet"
            value={undefined}
            offers={offeredIn(data)}
            onChange={nothingHappens}
          />
        ),
      },
    },
    {
      name: 'Combobox',
      also: ['ComboboxSheet'],
      Shown: Comboboxes,
      states: {
        disabled: ({ data }) => (
          <Combobox
            disabled
            label="Not now"
            value={'0'}
            choices={offeredIn(data)}
            onChange={nothingHappens}
          />
        ),
        busy: ({ data }) => (
          <Combobox
            busy
            label="Being saved"
            value={'0'}
            choices={offeredIn(data)}
            onChange={nothingHappens}
          />
        ),
        error: ({ data }) => (
          <Combobox
            label="Wrong"
            error={data.problem}
            value={'0'}
            choices={offeredIn(data)}
            onChange={nothingHappens}
          />
        ),
        empty: ({ data }) => (
          <Combobox
            label="Nothing yet"
            value={undefined}
            choices={offeredIn(data)}
            onChange={nothingHappens}
          />
        ),
      },
    },
    {
      name: 'ComboboxOfSeveral',
      Shown: SeveralAtOnce,
      states: {
        disabled: ({ data }) => (
          <ComboboxOfSeveral
            disabled
            label="Not now"
            values={['0']}
            choices={offeredIn(data)}
            onChange={nothingHappens}
          />
        ),
        busy: ({ data }) => (
          <ComboboxOfSeveral
            busy
            label="Being saved"
            values={['0']}
            choices={offeredIn(data)}
            onChange={nothingHappens}
          />
        ),
        error: ({ data }) => (
          <ComboboxOfSeveral
            label="Wrong"
            error={data.problem}
            values={['0']}
            choices={offeredIn(data)}
            onChange={nothingHappens}
          />
        ),
        empty: ({ data }) => (
          <ComboboxOfSeveral
            label="Nothing yet"
            values={[]}
            choices={offeredIn(data)}
            onChange={nothingHappens}
          />
        ),
      },
    },
    {
      name: 'RangeSlider',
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
    {
      name: 'SearchLine',
      Shown: Lines,
      states: {
        disabled: 'a window that is for searching has nothing else',
        busy: 'the list below it says that it looks',
        error: 'the list below it says what is missing',
        empty: 'it is empty at first',
      },
    },
  ],
};
