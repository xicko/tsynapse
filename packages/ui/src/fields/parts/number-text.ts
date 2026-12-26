const withThousands = /^-?\d{1,3}(,\d{3})+(\.\d+)?$/;
const plain = /^-?(\d+\.?\d*|\.\d+)$/;

export function readNumber(text: string): number | undefined {
  const typed = text.replace(/\s/g, '').replace('−', '-');
  const written = withThousands.test(typed) ? typed.replaceAll(',', '') : typed.replace(',', '.');
  return plain.test(written) ? Number(written) : undefined;
}

export function writeNumber(value: number): string {
  const [whole = '', decimals] = String(value).split('.');
  const grouped = whole.replace(/\B(?=(\d{3})+$)/g, ',');
  return decimals === undefined ? grouped : `${grouped}.${decimals}`;
}

const mostDecimals = 10;

export const withoutNoise = (value: number): number => Number(value.toFixed(mostDecimals));
