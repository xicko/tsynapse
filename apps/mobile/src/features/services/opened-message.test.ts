import { resolveHref } from 'expo-router/build/link/href';
import type { OpenedMessage } from 'tsynapse-native';

import { screenFor } from './opened-message';

type Files = { readonly readFileSync: (file: string, encoding: 'utf8') => string };
type Example = {
  readonly category: string;
  readonly data: Omit<OpenedMessage, 'category'>;
  readonly page: string;
};

const { readFileSync } = jest.requireActual<Files>('node:fs');
const root = (expect.getState().testPath ?? '').replace(/apps.mobile.+$/, '');
const examples = JSON.parse(
  readFileSync(`${root}server/internal/push/testdata/pages.json`, 'utf8'),
) as readonly Example[];

test.each(examples)('$category with $data opens $page', ({ category, data, page }) => {
  const screen = screenFor({ category, ...data });
  expect(screen === undefined ? '' : resolveHref(screen)).toBe(page);
});
