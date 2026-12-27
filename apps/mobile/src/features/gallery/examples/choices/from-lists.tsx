import { Combobox } from '@tsynapse/ui/fields/combobox';
import { ComboboxOfSeveral } from '@tsynapse/ui/fields/combobox-of-several';
import { SelectField } from '@tsynapse/ui/fields/select-field';
import { useState } from 'react';
import { YStack } from 'tamagui';

import type { SomeExamples } from '../../catalog';
import { nothingHappens, type ShownProps } from '../../example';
import type { MockData } from '../../mock-data';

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

export const fromLists = {
  SelectField: {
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
  Combobox: {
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
  ComboboxOfSeveral: {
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
} satisfies SomeExamples<'choices'>;
