import { digestOf, readPiece, type Content } from './digest.web';
import type { HandOver, UploadSource } from './types';

type Held = Content & {
  readonly thumbnail: () => Promise<Blob | undefined>;
  readonly handOver?: HandOver | undefined;
  readonly letGo?: () => void;
};

const held = new Map<string, Held>();

export function hold(transferId: string, content: Held): Promise<void> {
  dropSource(transferId);
  held.set(transferId, content);
  return Promise.resolve();
}

export function findSource(transferId: string): UploadSource | undefined {
  const content = held.get(transferId);
  if (!content) return undefined;
  return {
    read: (start, end) => readPiece(content, start, end),
    digest: (options) => digestOf(content, options),
    thumbnail: content.thumbnail,
    handOver: content.handOver,
  };
}

export function dropSource(transferId: string): void {
  held.get(transferId)?.letGo?.();
  held.delete(transferId);
}

export function dropUnknownSources(knownIds: ReadonlySet<string>): void {
  for (const transferId of held.keys()) {
    if (!knownIds.has(transferId)) dropSource(transferId);
  }
}
