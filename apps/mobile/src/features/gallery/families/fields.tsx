import { ArrowUp, Send } from '@tamagui/lucide-icons';
import { Button, IconButton, scale } from '@tsynapse/ui';
import { FieldWithEnd } from '@tsynapse/ui/fields/field-with-end';
import { SecretField } from '@tsynapse/ui/fields/secret-field';
import { TextBox } from '@tsynapse/ui/fields/text-box';
import { useState } from 'react';
import { YStack } from 'tamagui';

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
  ],
};
