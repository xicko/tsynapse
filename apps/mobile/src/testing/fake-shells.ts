import type { OpenShell, PhoneShells, ShellListener } from 'tsynapse-native';

type FakeShell = OpenShell & { listener?: ShellListener; output: string };

const encoder = new TextEncoder();

export function createFakeShells() {
  const shells = new Map<string, FakeShell>();
  const listeners = new Set<() => void>();
  const typed: string[] = [];
  const sizes: string[] = [];
  let hasRoot = false;
  let acknowledged = 0;

  const tell = () => {
    for (const listener of listeners) listener();
  };
  const end = (id: string, exitCode: number | null) => {
    const shell = shells.get(id);
    shells.delete(id);
    shell?.listener?.onEnded(exitCode);
    tell();
  };
  const native: PhoneShells = {
    list: () => [...shells.values()].map(({ id, openedAt, here }) => ({ id, openedAt, here })),
    onChanged: (listener) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
    hasRoot: () => hasRoot,
    open: (here) => {
      const output = here === 'root' ? '# ' : '$ ';
      const shell = { id: `here-${shells.size + 1}`, openedAt: Date.now(), here, output };
      shells.set(shell.id, shell);
      tell();
      return Promise.resolve(shell);
    },
    close: (id) => {
      end(id, null);
      return Promise.resolve();
    },
    join: (id, listener) => {
      const shell = shells.get(id);
      if (!shell) return null;
      shell.listener?.onReplaced();
      shell.listener = listener;
      return {
        replay: {
          output: encoder.encode(shell.output),
          seen: 0,
          isComplete: true,
          modes: '',
          skipped: 0,
        },
        acknowledge: (count) => {
          acknowledged += count;
        },
        type: (bytes) => typed.push(new TextDecoder().decode(bytes)),
        resize: (columns, rows) => sizes.push(`${columns}x${rows}`),
        leave: () => {
          if (shell.listener === listener) delete shell.listener;
        },
      };
    },
  };
  return {
    native,
    typed,
    sizes,
    end,
    acknowledged: () => acknowledged,
    root: () => {
      hasRoot = true;
    },
    print: (id: string, text: string) => shells.get(id)?.listener?.onOutput(encoder.encode(text)),
  };
}
