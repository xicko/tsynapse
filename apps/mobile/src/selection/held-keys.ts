type HeldKeys = { readonly adds: boolean; readonly reaches: boolean };

const isHeld = (event: unknown, key: string) =>
  typeof event === 'object' && event !== null && Reflect.get(event, key) === true;

export function heldKeys(event: unknown): HeldKeys {
  return {
    adds: isHeld(event, 'metaKey') || isHeld(event, 'ctrlKey'),
    reaches: isHeld(event, 'shiftKey'),
  };
}
