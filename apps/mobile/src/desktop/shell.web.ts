import { Channel, invoke, isTauri } from '@tauri-apps/api/core';

import type { DesktopShell, DesktopState, DesktopUpdate, Errand, FoundHub } from './desktop-shell';

async function call<Result = void>(
  command: string,
  parameters?: Record<string, unknown>,
): Promise<Result> {
  try {
    return await invoke<Result>(command, parameters);
  } catch (error) {
    throw error instanceof Error ? error : new Error(String(error));
  }
}

const shell: DesktopShell = {
  watch: (onState) => call('watch', { watcher: new Channel<DesktopState>(onState) }),
  listen: (onErrand) => call('listen', { page: new Channel<Errand>(onErrand) }),
  findHubs: () => call<readonly FoundHub[]>('find_hubs'),
  setHub: (address) => call('set_hub', { address }),
  setTheme: (theme) => call('set_theme', { theme }),
  setNode: (on) => call('set_node', { on }),
  setTerminal: (on) => call('set_terminal', { on }),
  setAgent: (on) => call('set_agent', { on }),
  setMirror: (on) => call('set_mirror', { on }),
  setStayAwake: (on) => call('set_stay_awake', { on }),
  addAgentFolder: () => call('add_agent_folder'),
  removeAgentFolder: (folder) => call('remove_agent_folder', { folder }),
  setReceive: (on) => call('set_receive', { on }),
  openReceiveFolder: () => call('open_receive_folder'),
  setStartAtLogin: (on) => call('set_start_at_login', { on }),
  setTray: (on) => call('set_tray', { on }),
  setNotifications: (on) => call('set_notifications', { on }),
  checkForUpdate: () => call<DesktopUpdate | null>('check_for_update'),
  installUpdate: () => call('install_update'),
};

export function findShell(): DesktopShell | undefined {
  return isTauri() ? shell : undefined;
}
