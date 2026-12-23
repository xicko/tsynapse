const kinds = ['text', 'search', 'email', 'url', 'tel', 'number'];
const textFields = ['textarea', 'input:not([type])', ...kinds.map((kind) => `input[type=${kind}]`)];

type Page = Pick<Document, 'querySelectorAll'>;
type TextField = HTMLInputElement | HTMLTextAreaElement;

export function hasTypedText(page: Page): boolean {
  const fields = page.querySelectorAll<TextField>(textFields.join());
  return Array.from(fields).some(({ readOnly, value }) => !readOnly && value.trim() !== '');
}
