import { Terminal } from '@xterm/xterm';

import { installBrowser } from '../testing/create-host';

import { limitMarks } from './limit-marks';

beforeAll(installBrowser);

const acute = '\u0301';

function cellsOf(text: string): Promise<readonly string[]> {
  const terminal = new Terminal({ allowProposedApi: true });
  limitMarks(terminal);
  return new Promise((resolve) => {
    terminal.write(text, () => {
      const line = terminal.buffer.active.getLine(0);
      const shown = Array.from({ length: terminal.buffer.active.cursorX }, (_, column) =>
        String(line?.getCell(column)?.getChars()),
      );
      terminal.dispose();
      resolve(shown);
    });
  });
}

test('a letter keeps its marks, and a wide one its width', async () => {
  const england = '🏴\u{e0067}\u{e0062}\u{e0065}\u{e006e}\u{e0067}\u{e007f}';
  const clusters = [`e${acute}`, 'นี้', `x${acute.repeat(8)}`, england, '한'];
  expect(await cellsOf(`${clusters.join('')}!`)).toEqual([
    `e${acute}`,
    'นี้',
    `x${acute.repeat(8)}`,
    england,
    '',
    '한',
    '',
    '!',
  ]);
});

test('marks without end are spread over cells, so that no cell takes long to draw', async () => {
  const cells = await cellsOf(`a${acute.repeat(30)}b`);
  expect(cells).toEqual([
    `a${acute.repeat(8)}`,
    acute.repeat(9),
    acute.repeat(9),
    acute.repeat(4),
    'b',
  ]);
});
