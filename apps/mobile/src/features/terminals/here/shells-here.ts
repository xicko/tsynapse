import { t } from '@lingui/core/macro';
import type { Terminal } from '@tsynapse/api';
import { useEffect } from 'react';
import { tsynapseNative, type OpenShell } from 'tsynapse-native';
import { create } from 'zustand';

export type OpenTerminal = Terminal & { readonly here?: 'app' };
export type OnThisPhone = { readonly here: 'app' };

const terminalOf = ({ id, openedAt }: OpenShell): OpenTerminal => ({
  id,
  nodeId: '',
  here: 'app',
  createdAt: new Date(openedAt).toISOString(),
});

const read = () => tsynapseNative.shells?.list().map(terminalOf) ?? [];

const useShellsStore = create(() => ({ open: read() }));

const lookAgain = () => useShellsStore.setState({ open: read() });

export const canOpenHere = () => tsynapseNative.shells !== null;

export function useTerminalsHere(): readonly OpenTerminal[] {
  useEffect(() => {
    lookAgain();
    return tsynapseNative.shells?.onChanged(lookAgain);
  }, []);
  return useShellsStore(({ open }) => open);
}

export const isOpenHere = (id: string) => read().some((terminal) => terminal.id === id);

export async function openHere(columns: number, rows: number): Promise<OpenTerminal> {
  if (!tsynapseNative.shells) throw new Error(t`This device cannot open a shell of its own`);
  const opened = await tsynapseNative.shells.open(columns, rows);
  lookAgain();
  return terminalOf(opened);
}

export async function closeHere(id: string): Promise<void> {
  await tsynapseNative.shells?.close(id);
}
