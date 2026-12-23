const hidden = {
  position: 'absolute',
  top: '0',
  left: '0',
  width: '1px',
  height: '1px',
  padding: '0',
  border: '0',
  outline: 'none',
  opacity: '0',
  fontSize: '16px',
  caretColor: 'transparent',
  pointerEvents: 'none',
} as const satisfies Partial<CSSStyleDeclaration>;

const attributes = {
  autocomplete: 'off',
  autocorrect: 'off',
  autocapitalize: 'off',
  spellcheck: 'false',
  enterkeyhint: 'enter',
};

export function createStrictField(): HTMLInputElement {
  const field = document.createElement('input');
  field.type = 'password';
  field.type = 'text';
  for (const [name, value] of Object.entries(attributes)) field.setAttribute(name, value);
  Object.assign(field.style, hidden);
  return field;
}
