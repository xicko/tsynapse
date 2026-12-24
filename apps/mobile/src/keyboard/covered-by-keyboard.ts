type Place = { readonly pageY: number; readonly height: number };

export function coveredByKeyboard(
  place: Place | null,
  keyboard: number,
  screen: number,
  mayHide = 0,
): number {
  'worklet';
  if (place === null || keyboard <= 0) return 0;
  return Math.max(0, place.pageY + place.height + keyboard - screen - mayHide);
}
