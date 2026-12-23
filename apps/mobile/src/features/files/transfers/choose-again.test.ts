import type { ChosenFile, ChosenFolder } from '../on-device/types';
import { chooseAgain } from './choose-again';
import type { TransferEngine } from './engine';
import type { SentGroup, Transfer } from './transfer';

const mockChosen: { files: readonly ChosenFile[] } = { files: [] };

jest.mock('../on-device/sources', () => ({
  chooseFiles: () => Promise.resolve(mockChosen.files),
  chooseFolder: (): Promise<ChosenFolder> => Promise.resolve(mockChosen),
}));

const trip: SentGroup = { key: 'trip', name: 'Trip', count: 9, sizeBytes: 90, fromFolder: true };
const discarded = jest.fn();
const chosen = jest.fn();
const engine = {
  choose: (transferId: string, { name, folder }: ChosenFile) => {
    chosen(transferId, [folder, name].filter(Boolean).join('/'));
    return Promise.resolve();
  },
} as unknown as TransferEngine;

const file = (name: string, folder?: string, sizeBytes = 10): ChosenFile => ({
  name,
  folder,
  sizeBytes,
  mediaType: undefined,
  keep: () => Promise.resolve(),
  discard: () => void discarded(name),
});

const missing = (id: string, name: string, folder?: string): Transfer => ({
  record: {
    ...{ kind: 'upload', id, name, folder, group: trip, sizeBytes: 10, doneBytes: 0 },
    ...{ hubUrl: 'http://hub', startedAt: 0, paused: false },
  },
  phase: { name: 'needs-file' },
});

beforeEach(() => {
  discarded.mockClear();
  chosen.mockClear();
});

test('the folder that is chosen again gives each file back to its own transfer', async () => {
  mockChosen.files = [
    file('index.ts', 'Trip/one'),
    file('index.ts', 'Trip/two'),
    file('done.ts', 'Trip'),
    file('changed.ts', 'Trip', 11),
  ];
  const left = [missing('2', 'index.ts', 'two'), missing('1', 'index.ts', 'one')];
  await chooseAgain(engine, [...left, missing('3', 'changed.ts')], trip);
  expect(chosen.mock.calls).toEqual([
    ['2', 'Trip/two/index.ts'],
    ['1', 'Trip/one/index.ts'],
  ]);
  expect(discarded.mock.calls).toEqual([['done.ts'], ['changed.ts']]);
});

test('files without a folder are found by their name and size', async () => {
  const loose = { ...trip, fromFolder: false };
  mockChosen.files = [file('b.jpg'), file('a.jpg')];
  await chooseAgain(engine, [missing('1', 'a.jpg'), missing('2', 'b.jpg')], loose);
  expect(chosen.mock.calls).toEqual([
    ['1', 'a.jpg'],
    ['2', 'b.jpg'],
  ]);
});
