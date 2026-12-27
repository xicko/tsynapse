import { DataTable } from '@tsynapse/ui/content/data-table';

import { doing, drawInBrowser, whenDrawn } from '@/testing/draw-in-browser';

const rows = ['Laptop', 'Desk', 'Attic'];

const all = (role: string) => Array.from(document.querySelectorAll<HTMLElement>(`[role=${role}]`));

test('a press anywhere on a row asks once, and the heading says the order', async () => {
  const onPress = jest.fn();
  const leave = await drawInBrowser(
    <DataTable
      label="Computers"
      columns={[
        { key: 'name', title: 'Name', value: ({ name }) => name },
        { key: 'length', title: 'Length', value: ({ name }) => name.length, numeric: true },
      ]}
      rows={rows.map((name) => ({ name }))}
      keyOf={({ name }) => name}
      empty="No computer yet"
      onPress={({ name }) => {
        onPress(name);
      }}
    />,
  );
  await whenDrawn('[role=rowheader]');
  const [first] = all('rowheader');
  await doing(() => first?.querySelector('button')?.click());
  await doing(() => all('cell')[1]?.click());
  expect(onPress.mock.calls).toEqual([['Laptop'], ['Desk']]);
  const [name] = all('columnheader');
  expect(name?.getAttribute('aria-sort')).toBeNull();
  await doing(() => name?.querySelector('button')?.click());
  expect(all('columnheader').map((heading) => heading.getAttribute('aria-sort'))).toEqual([
    'ascending',
    null,
  ]);
  expect(all('rowheader').map(({ textContent }) => textContent)).toEqual([
    'Attic',
    'Desk',
    'Laptop',
  ]);
  await leave();
});
