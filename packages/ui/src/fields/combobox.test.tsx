import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { useState } from 'react';

import { renderThemed } from '../testing/render';
import { WithSheets } from '../testing/sheets';
import { Combobox } from './combobox';
import { ComboboxOfSeveral } from './combobox-of-several';
import type { ListedSource } from './parts/listed';
import { SelectField } from './select-field';

const cities = [
  { value: 'berlin', label: 'Berlin', detail: 'Germany' },
  { value: 'bern', label: 'Bern', detail: 'Switzerland' },
  { value: 'zurich', label: 'Zürich', detail: 'Switzerland' },
  { value: 'oslo', label: 'Oslo', detail: 'Norway', foundBy: 'Christiania' },
];

const search = (text: string) => fireEvent.changeText(screen.getByPlaceholderText('Search'), text);
const labels = (role: 'radio' | 'checkbox') =>
  screen.queryAllByRole(role).map(({ props }) => String(props['aria-label']));

const sheetToClose = () => waitFor(() => expect(screen.queryAllByRole('heading').length).toBe(0));
const isOffered = (name: string) => screen.queryByRole('button', { name }) !== null;

function City({ choices = cities }: { readonly choices?: ListedSource }) {
  const [city, setCity] = useState<string | undefined>('oslo');
  return (
    <WithSheets>
      <Combobox canBeEmpty label="City" value={city} choices={choices} onChange={setCity} />
    </WithSheets>
  );
}

test('the chosen one stands first, a search finds the others, and a press chooses', async () => {
  renderThemed(<City />);
  fireEvent.press(screen.getByRole('button', { name: 'City, Oslo' }));
  await screen.findByRole('radio', { name: 'Oslo, Norway', checked: true });
  expect(labels('radio')[0]).toBe('Oslo, Norway');
  search('christ');
  expect(labels('radio')).toEqual(['Oslo, Norway']);
  search('zur');
  expect(labels('radio')).toEqual(['Zürich, Switzerland']);
  search('nowhere');
  expect(screen.getByText('Nothing found')).toBeOnTheScreen();
  search('switz ber');
  fireEvent.press(screen.getByRole('radio', { name: 'Bern, Switzerland' }));
  await screen.findByRole('button', { name: 'City, Bern' });
  await sheetToClose();
});

test('what was chosen can be taken back', async () => {
  renderThemed(<City />);
  fireEvent.press(screen.getByRole('button', { name: 'City, Oslo' }));
  fireEvent.press(await screen.findByRole('button', { name: 'Clear' }));
  await screen.findByRole('button', { name: 'City, Choose one' });
  await sheetToClose();
});

test('a list that did not load can be asked for again', async () => {
  const load = jest.fn().mockRejectedValueOnce(new Error('gone')).mockResolvedValue(cities);
  renderThemed(<City choices={load} />);
  fireEvent.press(screen.getByRole('button', { name: 'City, oslo' }));
  fireEvent.press(await screen.findByRole('button', { name: 'Try again' }));
  await screen.findByRole('radio', { name: 'Oslo, Norway', checked: true });
  expect(load).toHaveBeenCalledTimes(2);
});

test('several are handed on together, and only when it is done', async () => {
  const onChange = jest.fn();
  renderThemed(
    <WithSheets>
      <ComboboxOfSeveral label="Cities" values={['bern']} choices={cities} onChange={onChange} />
    </WithSheets>,
  );
  fireEvent.press(screen.getByRole('button', { name: 'Cities, Bern' }));
  fireEvent.press(await screen.findByRole('checkbox', { name: 'Oslo, Norway' }));
  fireEvent.press(screen.getByRole('checkbox', { name: 'Bern, Switzerland', checked: true }));
  fireEvent.press(screen.getByRole('checkbox', { name: 'Berlin, Germany' }));
  expect(onChange).not.toHaveBeenCalled();
  fireEvent.press(screen.getByRole('button', { name: 'Done' }));
  expect(onChange.mock.calls).toEqual([[['oslo', 'berlin']]]);
});

test('a select field opens its menu and hands on only another choice', async () => {
  const onChange = jest.fn();
  renderThemed(
    <WithSheets>
      <SelectField label="City" value="bern" offers={cities} onChange={onChange} />
    </WithSheets>,
  );
  const field = screen.getByRole('button', { name: 'City, Bern' });
  fireEvent.press(field);
  fireEvent.press(await screen.findByRole('button', { name: 'Bern, Switzerland' }));
  await waitFor(() => expect(isOffered('Oslo, Norway')).toBe(false));
  fireEvent.press(field);
  fireEvent.press(await screen.findByRole('button', { name: 'Oslo, Norway' }));
  await waitFor(() => expect(onChange.mock.calls).toEqual([['oslo']]));
});
