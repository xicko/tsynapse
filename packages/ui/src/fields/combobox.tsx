import { t } from '@lingui/core/macro';
import { useState } from 'react';

import type { FieldWords } from '../components/field-frame';
import { SheetButton, SheetButtons } from '../components/sheet-buttons';

import { closeCombobox, openCombobox } from './combobox-sheet';
import { ChooseFromList } from './parts/choose-from-list';
import { nameOfListed, type ListedSource } from './parts/listed';
import { PressedField } from './parts/pressed-field';

export type { Listed } from './parts/listed';

type ListProps<Value extends string> = Pick<FieldWords, 'label'> & {
  readonly value: Value | undefined;
  readonly choices: ListedSource<Value>;
  readonly searchLabel?: string;
  readonly canBeEmpty?: boolean;
  readonly onChange: (value: Value | undefined) => void;
};

type ComboboxProps<Value extends string> = FieldWords &
  ListProps<Value> & {
    readonly nothing?: string;
    readonly busy?: boolean;
    readonly disabled?: boolean;
  };

function OneFromList<Value extends string>({
  label,
  value,
  choices,
  searchLabel = t`Search`,
  canBeEmpty = false,
  onChange,
}: ListProps<Value>) {
  const [chosen] = useState(() => (value === undefined ? [] : [value]));
  const finish = (next: Value | undefined) => {
    if (next !== value) onChange(next);
    void closeCombobox();
  };
  return (
    <>
      <ChooseFromList
        label={label}
        searchLabel={searchLabel}
        source={choices}
        atFirst={chosen}
        chosen={chosen}
        onChoose={(next) => finish(next as Value)}
      />
      {canBeEmpty && value !== undefined ? (
        <SheetButtons>
          <SheetButton icon="clear" onPress={() => finish(undefined)}>{t`Clear`}</SheetButton>
        </SheetButtons>
      ) : null}
    </>
  );
}

export function Combobox<Value extends string>({
  hint,
  error,
  nothing = t`Choose one`,
  busy = false,
  disabled = false,
  ...list
}: ComboboxProps<Value>) {
  const { label, value, choices } = list;
  return (
    <PressedField
      label={label}
      hint={hint}
      error={error}
      opens="dialog"
      chosen={value === undefined ? undefined : nameOfListed(choices, value)}
      nothing={nothing}
      busy={busy}
      disabled={disabled}
      onOpen={() => openCombobox({ title: label, list: <OneFromList {...list} /> })}
    />
  );
}
