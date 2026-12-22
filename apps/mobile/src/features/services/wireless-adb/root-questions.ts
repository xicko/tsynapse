import { confirm } from '@tsynapse/ui';

const fullControl =
  'A computer that this phone already allows for USB debugging gets full control of the phone without another question. ';

export function askToOpen(port: number): Promise<boolean> {
  return confirm({
    title: 'Open ADB to your tailnet?',
    message:
      `This opens port ${port} on this phone with root. ` +
      'Every device on your tailnet can reach it, other networks cannot. ' +
      fullControl +
      'The Wi-Fi this phone is on can see that ADB runs, with the model and serial number of the phone. ' +
      'The port stays open until you close it here or restart the phone.',
    confirmLabel: 'Open the port',
  });
}

export function askToLimit(port: number, opensAfterRestart: boolean): Promise<boolean> {
  return confirm({
    title: 'Limit ADB to your tailnet?',
    message:
      `This limits port ${port} on this phone with root and starts ADB again. ` +
      'Every device on your tailnet can still reach it, other networks no longer can. ' +
      fullControl +
      (opensAfterRestart
        ? 'The module of tsynapse sets the limit again after a restart.'
        : 'The limit ends when the phone restarts. What opened the port may then open it to every network again.'),
    confirmLabel: 'Limit the port',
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
