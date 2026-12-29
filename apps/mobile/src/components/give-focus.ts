type Focusable = { readonly focus: () => void };

const isFocusable = (element: object): element is Focusable =>
  'focus' in element && typeof element.focus === 'function';

export function giveFocus(element: object | null): void {
  if (element && isFocusable(element)) element.focus();
}
