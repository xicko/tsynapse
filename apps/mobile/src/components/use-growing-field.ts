type GrowingField = { readonly maxH?: number };

export function useGrowingField(_text: string, tallest?: number): GrowingField {
  return tallest === undefined ? {} : { maxH: tallest };
}
