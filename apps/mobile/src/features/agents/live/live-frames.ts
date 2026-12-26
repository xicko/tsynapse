export type LiveKind = 'message' | 'thinking' | 'output' | 'checking';

export type LiveBlock = {
  readonly id: string;
  readonly kind: LiveKind;
  readonly text: string;
};

export type LiveEnding = { readonly id: string; readonly sequence: number | undefined };

export type LiveFrame =
  | {
      readonly type: 'snapshot';
      readonly blocks: readonly LiveBlock[];
      readonly ended: readonly LiveEnding[];
    }
  | { readonly type: 'open'; readonly block: LiveBlock }
  | { readonly type: 'text'; readonly id: string; readonly text: string }
  | { readonly type: 'done'; readonly ending: LiveEnding };

type Fields = Readonly<Record<string, unknown>>;

const kinds: ReadonlySet<unknown> = new Set<LiveKind>([
  'message',
  'thinking',
  'output',
  'checking',
]);

function isObject(value: unknown): value is Fields {
  return typeof value === 'object' && value !== null;
}

function isKind(value: unknown): value is LiveKind {
  return kinds.has(value);
}

function readBlock({ id, kind, text = '' }: Fields): LiveBlock | undefined {
  if (typeof id !== 'string' || !isKind(kind) || typeof text !== 'string') return undefined;
  return { id, kind, text };
}

function readEnding({ id, sequence }: Fields): LiveEnding | undefined {
  if (typeof id !== 'string') return undefined;
  return { id, sequence: typeof sequence === 'number' ? sequence : undefined };
}

function readAll<Item>(
  value: unknown,
  read: (fields: Fields) => Item | undefined,
): readonly Item[] {
  if (!Array.isArray(value)) return [];
  return value.filter(isObject).flatMap((fields) => read(fields) ?? []);
}

function readFrame(fields: Fields): LiveFrame | undefined {
  const { type, id, text } = fields;
  switch (type) {
    case 'snapshot':
      return {
        type,
        blocks: readAll(fields['blocks'], readBlock),
        ended: readAll(fields['ended'], readEnding),
      };
    case 'open': {
      const block = readBlock(fields);
      return block && { type, block };
    }
    case 'text':
      return typeof id === 'string' && typeof text === 'string' ? { type, id, text } : undefined;
    case 'done': {
      const ending = readEnding(fields);
      return ending && { type, ending };
    }
    default:
      return undefined;
  }
}

export function parseLiveFrame(message: string): LiveFrame | undefined {
  try {
    const value: unknown = JSON.parse(message);
    return isObject(value) ? readFrame(value) : undefined;
  } catch {
    return undefined;
  }
}
