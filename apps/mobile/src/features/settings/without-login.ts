import { t } from '@lingui/core/macro';
import { confirm } from '@tsynapse/ui';
import { useEffect, useRef } from 'react';

import type { DesktopState } from '@/desktop/desktop-shell';
import { openSheet } from '@/sheets/open-sheet';

const plainFolder = /^[\p{L}\p{N} .:_\\/-]+$/u;

const offersMore = ({ terminal, agent, receiveFolder }: DesktopState) =>
  terminal || agent || receiveFolder !== null;

const quoted = (option: string, value: string) => `${option} '${value}'`;

export function optionsOf(state: DesktopState): string {
  const roots = state.agentFolders.filter((folder) => plainFolder.test(folder));
  const received = state.receiveFolder ?? '';
  const agents = state.agent && roots.length > 0;
  const files = plainFolder.test(received);
  const offered = {
    battery: true,
    wake: state.wake,
    adb: state.adb,
    power: state.power,
    terminal: state.terminal,
    agent: agents,
    files,
    folders: state.folders,
    explorer: state.explorer,
  };
  const names = Object.entries(offered).flatMap(([name, isOn]) => (isOn ? [name] : []));
  return [
    `--capabilities ${names.join(',')}`,
    ...(agents ? [quoted('--agent-roots', roots.join(','))] : []),
    ...(files ? [quoted('--receive-dir', received)] : []),
  ].join(' ');
}

async function ask(state: DesktopState) {
  const wantsCommand = await confirm({
    title: t`Also before somebody logs in?`,
    message: t`This app works only while you are logged in. One command lets tsynapse start with the computer.`,
    confirmLabel: t`Show the command`,
    icon: 'shell',
    because: 'access',
  });
  if (!wantsCommand) return;
  void openSheet('add-computer-sheet', {
    system: 'windows',
    displayName: t`This computer`,
    options: optionsOf(state),
  });
}

export function useOfferWithoutLogin(state: DesktopState) {
  const offers = offersMore(state);
  const offered = useRef(offers);
  useEffect(() => {
    if (offers && !offered.current && state.system === 'windows') void ask(state);
    offered.current = offers;
  }, [offers, state]);
}
