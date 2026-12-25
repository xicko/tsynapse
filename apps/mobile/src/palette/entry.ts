import type { X } from '@tamagui/lucide-icons';

export type EntryKind =
  | 'Page'
  | 'Action'
  | 'Device'
  | 'Computer'
  | 'Project'
  | 'Agent'
  | 'Terminal'
  | 'Schedule'
  | 'File';

export type Entry = {
  readonly id: string;
  readonly kind: EntryKind;
  readonly label: string;
  readonly detail?: string | undefined;
  readonly words?: string;
  readonly keys?: string | undefined;
  readonly blocked?: string | undefined;
  readonly icon: typeof X;
  readonly staysHere?: boolean;
  readonly run: () => void;
};
