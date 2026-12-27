import { useEffect, useRef, type RefObject } from 'react';

const textFields =
  'textarea, input:not([type=checkbox], [type=radio], [role=searchbox], [role=combobox])';

type TextField = HTMLInputElement | HTMLTextAreaElement;

const textFieldAt = (target: EventTarget | null) =>
  target instanceof Element ? target.closest<TextField>(textFields) : null;

export function useTypedField(body: RefObject<HTMLElement | null>): () => TextField | undefined {
  const before = useRef(new Map<TextField, string>());
  useEffect(() => {
    const element = body.current;
    const remember = ({ target }: Event) => {
      const field = textFieldAt(target);
      if (field && !before.current.has(field)) before.current.set(field, field.value);
    };
    if (document.activeElement && element?.contains(document.activeElement)) {
      const field = textFieldAt(document.activeElement);
      if (field) before.current.set(field, field.value);
    }
    element?.addEventListener('focusin', remember);
    return () => element?.removeEventListener('focusin', remember);
  }, [body]);

  return () =>
    [...before.current].find(([field, value]) => field.isConnected && field.value !== value)?.[0];
}
