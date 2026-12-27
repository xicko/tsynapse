import { ArrowUp, Send } from '@tamagui/lucide-icons';
import { Button, FieldNote, IconButton, scale, SearchField, Text, TextField } from '@tsynapse/ui';
import { CodeField } from '@tsynapse/ui/fields/code-field';
import { FieldWithEnd } from '@tsynapse/ui/fields/field-with-end';
import { NumberField } from '@tsynapse/ui/fields/number-field';
import { SearchLine } from '@tsynapse/ui/fields/search-line';
import { SecretField } from '@tsynapse/ui/fields/secret-field';
import { TextBox } from '@tsynapse/ui/fields/text-box';
import { useState } from 'react';
import { View, YStack } from 'tamagui';

import { MultilineField } from '@/features/agents/multiline-field';

import type { Examples } from '../catalog';
import { nothingHappens, type ShownProps } from '../example';

function LongFields({ data }: ShownProps) {
  const [text, setText] = useState(data.text);
  const shared = { minH: scale.size[11], mostLines: 8, onChangeText: setText };
  return (
    <MultilineField
      label={data.labels[0] ?? ''}
      hint={data.line}
      value={text}
      onChangeText={setText}
      minH={threeLines}
      tallest={200}
    />
  );
}

function TextFields({ data }: ShownProps) {
  const [text, setText] = useState(data.address);
  const [label = ''] = data.labels;
  return <TextField label={label} hint={data.line} value={text} onChangeText={setText} />;
}

function SearchFields({ data }: ShownProps) {
  const [text, setText] = useState(data.address);
  return <SearchField label="Search" value={text} onChange={setText} />;
}

function Notes({ data }: ShownProps) {
  return (
    <YStack>
      <FieldNote hint={data.text} />
      <FieldNote error={data.problem} />
    </YStack>
  );
}

const threeLines = scale.size[11];

const mostLines = 6;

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
      mostLines={mostLines}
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
        mostLines={mostLines}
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

const someCode = '481920';

const whatHoldsIt = 'the button that saves it shows the wait';

export const examples: Examples<'fields'> = {
  TextField: {
    Shown: TextFields,
    states: {
      disabled: ({ data }) => <TextField disabled label="Not now" value={data.line} />,
      busy: whatHoldsIt,
      error: ({ data }) => <TextField label="Wrong" error={data.problem} value={data.line} />,
      empty: ({ data }) => <TextField label="Nothing yet" placeholder={data.line} value="" />,
    },
  },
  TextBox: {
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
  MultilineField: {
    Shown: LongFields,
    states: {
      disabled: ({ data }) => (
        <MultilineField disabled label="Not now" value={data.line} minH={threeLines} />
      ),
      busy: whatHoldsIt,
      error: ({ data }) => (
        <MultilineField label="Wrong" error={data.problem} value="" minH={threeLines} />
      ),
      empty: ({ data }) => (
        <MultilineField label="Nothing yet" placeholder={data.line} value="" minH={threeLines} />
      ),
    },
  },
  SearchField: {
    Shown: SearchFields,
    states: {
      disabled: ({ data }) => (
        <SearchField disabled label="Not now" value={data.line} onChange={nothingHappens} />
      ),
      busy: ({ data }) => (
        <SearchField busy label="Searching" value={data.line} onChange={nothingHappens} />
      ),
      error: 'the list below it says what is wrong',
      empty: () => <SearchField label="Nothing typed" value="" onChange={nothingHappens} />,
    },
  },
  SearchLine: {
    Shown: Lines,
    states: {
      disabled: 'a window that is for searching has nothing else',
      busy: 'the list below it says that it looks',
      error: 'the list below it says what is missing',
      empty: 'it is empty at first',
    },
  },
  SecretField: {
    Shown: SecretFields,
    states: {
      disabled: ({ data }) => <SecretField disabled label="Not now" value={data.line} />,
      busy: whatHoldsIt,
      error: ({ data }) => <SecretField label="Wrong" error={data.problem} value={data.line} />,
      empty: () => <SecretField label="Nothing yet" value="" />,
    },
  },
  NumberField: {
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
  CodeField: {
    Shown: Codes,
    states: {
      disabled: () => (
        <CodeField disabled label="Not now" value={someCode} onChange={nothingHappens} />
      ),
      busy: whatHoldsIt,
      error: ({ data }) => (
        <CodeField label="Wrong" error={data.problem} value={someCode} onChange={nothingHappens} />
      ),
      empty: () => <CodeField label="Nothing yet" value="" onChange={nothingHappens} />,
    },
  },
  FieldWithEnd: {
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
  FieldNote: { Shown: Notes, states: 'only shows' },
};
