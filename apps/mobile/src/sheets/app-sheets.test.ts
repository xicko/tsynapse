import { sheets } from './app-sheets';
import type * as OnTheWeb from './app-sheets.web';

const { sheets: sheetsOnTheWeb } = jest.requireActual<typeof OnTheWeb>('./app-sheets.web');

test('the web loads late what a phone has at once, and nothing else', async () => {
  const onTheWeb = await Promise.all(
    Object.entries(sheetsOnTheWeb).map(async ([id, sheet]) => [
      id,
      'load' in sheet ? await sheet.load() : sheet,
    ]),
  );
  expect(Object.fromEntries(onTheWeb)).toEqual(sheets);
});
