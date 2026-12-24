export function useGrowingField(_text: string, tallest?: number): object {
  return { numberOfLines: undefined, ...(tallest === undefined ? {} : { maxH: tallest }) };
}
