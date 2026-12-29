import { requireNativeModule, type NativeModule } from 'expo';

import type { PhoneShells, ShellListener, ShellReplay } from './phone-shells';

type OfViewer = { readonly viewer: number };

type ShellEvents = {
  onChanged: () => void;
  onOutput: (event: OfViewer & { readonly output: Uint8Array }) => void;
  onReplaced: (event: OfViewer) => void;
  onEnded: (event: OfViewer & { readonly exitCode: number | null }) => void;
};

declare class ShellModule extends NativeModule<ShellEvents> {
  list: PhoneShells['list'];
  hasRoot: PhoneShells['hasRoot'];
  open: PhoneShells['open'];
  close: PhoneShells['close'];
  join(id: string): (OfViewer & ShellReplay) | null;
  leave(viewer: number): void;
  acknowledge(viewer: number, count: number): void;
  type(viewer: number, bytes: Uint8Array): void;
  resize(viewer: number, columns: number, rows: number): void;
}

const shell = requireNativeModule<ShellModule>('TsynapseShell');
const listeners = new Map<number, ShellListener>();

function forget(viewer: number): ShellListener | undefined {
  const listener = listeners.get(viewer);
  listeners.delete(viewer);
  return listener;
}

shell.addListener('onOutput', ({ viewer, output }) => listeners.get(viewer)?.onOutput(output));
shell.addListener('onReplaced', ({ viewer }) => forget(viewer)?.onReplaced());
shell.addListener('onEnded', ({ viewer, exitCode }) => forget(viewer)?.onEnded(exitCode));

export const phoneShells: PhoneShells = {
  list: () => shell.list(),
  onChanged: (listener) => {
    const subscription = shell.addListener('onChanged', listener);
    return () => subscription.remove();
  },
  hasRoot: () => shell.hasRoot(),
  open: (here, columns, rows) => shell.open(here, columns, rows),
  close: (id) => shell.close(id),
  join: (id, listener) => {
    const joined = shell.join(id);
    if (!joined) return null;
    const { viewer, ...replay } = joined;
    listeners.set(viewer, listener);
    return {
      replay,
      acknowledge: (count) => shell.acknowledge(viewer, count),
      type: (bytes) => shell.type(viewer, bytes),
      resize: (columns, rows) => shell.resize(viewer, columns, rows),
      leave: () => {
        forget(viewer);
        shell.leave(viewer);
      },
    };
  },
};
