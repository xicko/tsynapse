import { hasTypedText } from './typed-text';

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
