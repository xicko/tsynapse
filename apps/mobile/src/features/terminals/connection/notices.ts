export type Replay = { readonly bytes: number; readonly complete: boolean };

export type HubNotice =
  { readonly replay: Replay; readonly exitCode?: never } | { readonly exitCode: number };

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

export function parseNotice(text: string): HubNotice | undefined {
  const notice = read(text);
  if (!isRecord(notice)) return undefined;
  const { exitCode, replay } = notice;
  if (typeof exitCode === 'number') return { exitCode };
  if (!isRecord(replay)) return undefined;
  const { bytes, complete } = replay;
  if (typeof bytes !== 'number' || typeof complete !== 'boolean') return undefined;
  return { replay: { bytes, complete } };
}
