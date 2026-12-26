import type { OpenedMessage } from 'tsynapse-native';

type Opener = (message: OpenedMessage) => void;

let opener: Opener | undefined;

export function openWith(next: Opener): () => void {
  opener = next;
  return () => {
    if (opener === next) opener = undefined;
  };
}

export function opensElsewhere(message: OpenedMessage): boolean {
  opener?.(message);
  return opener !== undefined;
}
