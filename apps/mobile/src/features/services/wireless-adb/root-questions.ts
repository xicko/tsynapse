import { confirm } from '@tsynapse/ui';

const fullControl =
  'A computer that this phone already allows for USB debugging gets full control of the phone without another question. ';

export function askToOpen(port: number, hasOtherModule: boolean): Promise<boolean> {
  return confirm({
    title: 'Open ADB to your tailnet?',
    message:
      `This opens port ${port} on this phone with root and keeps it open until you close it here, also after a restart. ` +
      'Every device on your tailnet can reach it, other networks cannot. ' +
      fullControl +
      'The Wi-Fi this phone is on can see that ADB runs, with the model and serial number of the phone. ' +
      (hasOtherModule
        ? 'The module that already opens ADB on this phone stays as it is.'
        : 'With Magisk, a small module of this app opens the port before you unlock the phone.'),
    confirmLabel: 'Open the port',
  });
}

export function askToLimit(port: number): Promise<boolean> {
  return confirm({
    title: 'Limit ADB to your tailnet?',
    message:
      `This limits port ${port} on this phone with root and starts ADB again. ` +
      'Every device on your tailnet can still reach it, other networks no longer can. ' +
      fullControl +
      'What opened the port may open it to every network again when the phone restarts. ' +
      'tsynapse then limits it again, which can take a quarter of an hour.',
    confirmLabel: 'Limit the port',
  });
}
