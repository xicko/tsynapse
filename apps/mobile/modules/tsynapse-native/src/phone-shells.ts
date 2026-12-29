export type Here = 'app' | 'root';

export type OpenShell = { readonly id: string; readonly openedAt: number; readonly here: Here };

export type ShellReplay = {
  readonly output: Uint8Array;
  readonly seen: number;
  readonly isComplete: boolean;
  readonly modes: string;
  readonly skipped: number;
};

export type ShellListener = {
  readonly onOutput: (output: Uint8Array) => void;
  readonly onReplaced: () => void;
  readonly onEnded: (exitCode: number | null) => void;
};

export type JoinedShell = {
  readonly replay: ShellReplay;
  readonly acknowledge: (count: number) => void;
  readonly type: (bytes: Uint8Array) => void;
  readonly resize: (columns: number, rows: number) => void;
  readonly leave: () => void;
};

export type PhoneShells = {
  readonly list: () => readonly OpenShell[];
  readonly onChanged: (listener: () => void) => () => void;
  readonly hasRoot: () => boolean;
  readonly open: (here: Here, columns: number, rows: number) => Promise<OpenShell>;
  readonly close: (id: string) => Promise<void>;
  readonly join: (id: string, listener: ShellListener) => JoinedShell | null;
};
