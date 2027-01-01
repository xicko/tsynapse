import { newLineItem } from './new-line-item';

test('the item brings the keyboard back to the field and begins a line there', async () => {
  const field = document.body.appendChild(document.createElement('textarea'));
  const inserted = new Promise<readonly unknown[]>((resolve) => {
    Object.assign(document, {
      execCommand: (...command: readonly unknown[]) => resolve([document.activeElement, command]),
    });
  });

  newLineItem(() => field.focus()).run();

  expect(await inserted).toEqual([field, ['insertText', false, '\n']]);
  field.remove();
  Reflect.deleteProperty(document, 'execCommand');
});
