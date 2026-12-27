export function createOffer() {
  let take: (() => void) | undefined;
  let field: unknown;
  return {
    aroundField: (next: unknown) => {
      field = next;
    },
    focusField: () => {
      if (field instanceof HTMLElement) field.querySelector('textarea')?.focus();
    },
    stand: (next: () => void) => {
      take = next;
      return () => {
        take = undefined;
      };
    },
    takesKey: (key: string): boolean => {
      if (key !== 'Tab' || !take) return false;
      take();
      return true;
    },
  };
}
