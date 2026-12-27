import { t } from '@lingui/core/macro';
type Primitive = string | number | boolean | null | undefined;

type ArrayShape<Item> = { readonly [index: number]: Item; readonly length: number };

export type Answer<Data> = Data extends Primitive
  ? Data
  : Data extends ArrayShape<infer Item>
    ? readonly Answer<Item>[]
    : { [Key in keyof Data]: Answer<Data[Key]> };

export async function unwrap<Data>(call: Promise<{ readonly data?: Data }>): Promise<Answer<Data>> {
  const { data } = await call;
  if (data === undefined) throw new Error(t`The hub sent an empty answer.`);
  return data as Answer<Data>;
}
