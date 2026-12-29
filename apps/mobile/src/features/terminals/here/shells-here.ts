import { t } from '@lingui/core/macro';
import type { Terminal } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';
import { useEffect } from 'react';
import { tsynapseNative, type Here, type OpenShell } from 'tsynapse-native';
import { create } from 'zustand';

export type OpenTerminal = Terminal & { readonly here?: Here };
export type OnThisPhone = { readonly here: Here };

const terminalOf = ({ id, openedAt, here }: OpenShell): OpenTerminal => ({
  id,
  nodeId: '',
  here,
  createdAt: new Date(openedAt).toISOString(),
});

const read = () => tsynapseNative.shells?.list().map(terminalOf) ?? [];

const useShellsStore = create(() => ({ open: read() }));

const lookAgain = () => useShellsStore.setState({ open: read() });

export const canOpenHere = () => tsynapseNative.shells !== null;
export const canOpenWithRoot = () => tsynapseNative.shells?.hasRoot() ?? false;

export function askForRoot(): Promise<boolean> {
  return confirm({
    title: t`Open a shell with root?`,
    message: t`It can change and delete everything on this phone, also other apps and Android. Your root app may ask too.`,
    confirmLabel: t`Open with root`,
    icon: 'root',
    because: 'access',
  });
}

export function useTerminalsHere(): readonly OpenTerminal[] {
  useEffect(() => {
    lookAgain();
    return tsynapseNative.shells?.onChanged(lookAgain);
  }, []);
  return useShellsStore(({ open }) => open);
}

export const isOpenHere = (id: string) => read().some((terminal) => terminal.id === id);

export async function openHere(
  { here }: OnThisPhone,
  columns: number,
  rows: number,
): Promise<OpenTerminal> {
  if (!tsynapseNative.shells) throw new Error(t`This device cannot open a shell of its own`);
  const opened = await tsynapseNative.shells.open(here, columns, rows);
  lookAgain();
  return terminalOf(opened);
}

export async function closeHere(id: string): Promise<void> {
  await tsynapseNative.shells?.close(id);
}
