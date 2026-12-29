import { phoneReasons } from './phone-reasons';

type Files = {
  readonly readdirSync: (folder: string) => readonly string[];
  readonly readFileSync: (file: string, encoding: 'utf8') => string;
};

const { readdirSync, readFileSync } = jest.requireActual<Files>('node:fs');
const app = (expect.getState().testPath ?? '').replace(/src.+$/, '');
const kotlin = `${app}modules/tsynapse-native/android/src/main/java/expo/modules/tsynapsenative/explorer/`;
const thrown = /(?:ExplorerException\(\s*Trouble\.\w+,\s*|badName\()"([^"$]+)"/g;

test('each reason that the phone gives has words of the app', () => {
  const told = readdirSync(kotlin).flatMap((file) =>
    [...readFileSync(`${kotlin}${file}`, 'utf8').matchAll(thrown)].map(([, reason]) => reason),
  );
  expect([...new Set(told)].sort()).toEqual(Object.keys(phoneReasons).sort());
});
