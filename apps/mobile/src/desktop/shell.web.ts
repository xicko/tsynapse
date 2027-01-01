import { Channel, invoke, isTauri, type InvokeOptions } from '@tauri-apps/api/core';

import type {
  DeliveredWay,
  DeliveryProgress,
  DesktopShell,
  DesktopState,
  Errand,
  FetchEnd,
  FilesToSend,
  FoundHub,
} from './desktop-shell';

async function call<Result = void>(
  command: string,
  parameters?: Record<string, unknown> | ArrayBuffer,
  options?: InvokeOptions,
): Promise<Result> {
  try {
    return await invoke<Result>(command, parameters, options);
  } catch (error) {
    throw error instanceof Error ? error : new Error(String(error));
  }
}

const shell: DesktopShell = {
  watch: (onState) => call('watch', { watcher: new Channel<DesktopState>(onState) }),
  listen: (onErrand) => call('listen', { page: new Channel<Errand>(onErrand) }),
  findHubs: () => call<readonly FoundHub[]>('find_hubs'),
  setHub: (address, others) => call('set_hub', { address, others }),
  setTheme: (theme) => call('set_theme', { theme }),
  setColor: (color) => call('set_color', { color }),
  setSize: (percent) => call('set_size', { percent }),
  setLanguage: (language) => call('set_language', { language }),
  setNode: (on) => call('set_node', { on }),
  setWake: (on) => call('set_wake', { on }),
  setAdb: (on) => call('set_adb', { on }),
  setPower: (on) => call('set_power', { on }),
  setTerminal: (on) => call('set_terminal', { on }),
  setAgent: (on) => call('set_agent', { on }),
  setFolders: (on) => call('set_folders', { on }),
  setExplorer: (on) => call('set_explorer', { on }),
  setMirror: (on) => call('set_mirror', { on }),
  setCamera: (on) => call('set_camera', { on }),
  setStayAwake: (on) => call('set_stay_awake', { on }),
  addAgentFolder: () => call('add_agent_folder'),
  removeAgentFolder: (folder) => call('remove_agent_folder', { folder }),
  setReceive: (on) => call('set_receive', { on }),
  openReceiveFolder: () => call('open_receive_folder'),
  openScreen: (system, address) => call('open_screen', { system, address }),
  openSession: (session) => call('open_session', { session }),
  setStartAtLogin: (on) => call('set_start_at_login', { on }),
  setTray: (on) => call('set_tray', { on }),
  setNotifications: (on) => call('set_notifications', { on }),
  setClipboard: (on) => call('set_clipboard', { on }),
  sendKept: (id) => call('send_kept', { id }),
  takeText: (taken) => call('take_text', { taken }),
  takePicture: (picture) => call('take_picture', picture),
  takeFilesToSend: (most, mostCounted) =>
    call<FilesToSend | null>('take_files_to_send', { most, mostCounted }),
  chooseFilesToSend: (kind, most, mostCounted) =>
    call<FilesToSend | null>('choose_files_to_send', { kind, most, mostCounted }),
  beginCopy: (size) => call<number | null>('begin_copy', { size }),
  addToCopy: (id, piece) => call('add_to_copy', piece, { headers: { copy: String(id) } }),
  deliverFile: (file, wish, onProgress) =>
    call<DeliveredWay>('deliver_file', {
      file,
      wish,
      told: new Channel<DeliveryProgress>(onProgress),
    }),
  stopDelivery: (id) => call('stop_delivery', { id }),
  fetchFile: (order, onProgress) =>
    call<FetchEnd>('fetch_file', { order, told: new Channel<DeliveryProgress>(onProgress) }),
  forgetDownload: (id, request) => call('forget_download', { id, request }),
  tellDownload: (name) => call('tell_download', { name }),
  readFileToSend: (id, start, end) => call<ArrayBuffer>('read_file_to_send', { id, start, end }),
  forgetFilesToSend: (ids) => call('forget_files_to_send', { ids }),
  ignoreNextCopy: (on) => call('ignore_next_copy', { on }),
  hidePanel: () => call('hide_panel'),
  openFromPanel: (errand) => call('open_from_panel', { errand }),
  setPanelShortcut: (part, keys) => call('set_panel_shortcut', { part, keys }),
  setPaste: (on) => call('set_paste', { on }),
  setUpdateByItself: (on) => call('set_update_by_itself', { on }),
  checkForUpdate: () => call('check_for_update'),
  installUpdate: () => call('install_update'),
  putOffUpdate: () => call('put_off_update'),
};

export function findShell(): DesktopShell | undefined {
  return isTauri() ? shell : undefined;
}
