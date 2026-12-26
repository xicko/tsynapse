import type { paths } from '@tsynapse/api';

type JsonOf<Operation> = Operation extends {
  responses: { 200: { content: { 'application/json': infer Body } } };
}
  ? Body
  : never;

type Readable = {
  [Path in keyof paths]: [JsonOf<paths[Path]['get']>] extends [never] ? never : Path;
}[keyof paths];

export type EveryAnswer = { readonly [Path in Readable]: JsonOf<paths[Path]['get']> };
