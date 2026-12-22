import { confirm } from '@tsynapse/ui';

export function askToOpen(port: number): Promise<boolean> {
  return confirm({
    title: 'Open ADB to your tailnet?',
    message:
      `This opens port ${port} on this phone with root. ` +
      'Every device on your tailnet can reach it, other networks cannot. ' +
      'A computer that this phone already allows for USB debugging gets full control of the phone without another question. ' +
      'The port stays open until you close it here or restart the phone.',
    confirmLabel: 'Open the port',
  });
}

export function askToKeep(port: number): Promise<boolean> {
  return confirm({
    title: 'Open it after every restart?',
    message:
      `This installs a Magisk module that is part of this app. ` +
      `Each time the phone starts, also before you unlock it, the module opens port ${port} to every device on your tailnet. ` +
      'It does so until you turn it off here.',
    confirmLabel: 'Install the module',
  });
}
