export type Replay = {
  readonly bytes: number;
  readonly complete: boolean;
  readonly modes: string;
};

export type HubNotice =
  | { readonly kind: 'replay'; readonly replay: Replay }
  | { readonly kind: 'input'; readonly room: number }
  | { readonly kind: 'exit'; readonly exitCode: number };

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null;
}

function read(text: string): unknown {
  try {
    return JSON.parse(text);
  } catch {
    return undefined;
  }
}

function readReplay(value: unknown): Replay | undefined {
  if (!isRecord(value)) return undefined;
  const { bytes, complete, modes } = value;
  return typeof bytes === 'number' && typeof complete === 'boolean' && typeof modes === 'string'
    ? { bytes, complete, modes }
    : undefined;
}

export function parseNotice(text: string): HubNotice | undefined {
  const notice = read(text);
  if (!isRecord(notice)) return undefined;
  const { exitCode, input } = notice;
  if (typeof exitCode === 'number') return { kind: 'exit', exitCode };
  if (typeof input === 'number') return { kind: 'input', room: input };
  const replay = readReplay(notice['replay']);
  return replay && { kind: 'replay', replay };
}
