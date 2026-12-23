import { renderHook } from '@testing-library/react-native';
import { Platform } from 'react-native';

import { hasTypedText, useKeepTypedText } from './typed-text';

type Field = { readonly value: string; readonly readOnly?: boolean };

function pageWith(...fields: readonly Field[]): Document {
  const shown = fields.map((field) => ({ readOnly: false, ...field }));
  return { querySelectorAll: () => shown } as unknown as Document;
}

test('only text that somebody typed counts', () => {
  expect(hasTypedText(pageWith())).toBe(false);
  expect(hasTypedText(pageWith({ value: '' }, { value: ' \n' }))).toBe(false);
  expect(hasTypedText(pageWith({ value: 'an address to copy', readOnly: true }))).toBe(false);
  expect(hasTypedText(pageWith({ value: '' }, { value: 'half a note' }))).toBe(true);
});

test('the page may be closed unless there is typed text', () => {
  const page = new EventTarget();
  const scope = { window: page, document: pageWith() };
  const before = { window: globalThis.window, document: globalThis.document };
  const mayClose = () => page.dispatchEvent(new Event('beforeunload', { cancelable: true }));
  jest.replaceProperty(Platform, 'OS', 'web');
  Object.assign(globalThis, scope);
  try {
    const { unmount } = renderHook(useKeepTypedText);
    expect(mayClose()).toBe(true);
    globalThis.document = pageWith({ value: 'half a note' });
    expect(mayClose()).toBe(false);
    unmount();
    expect(mayClose()).toBe(true);
  } finally {
    Object.assign(globalThis, before);
    jest.restoreAllMocks();
  }
});
