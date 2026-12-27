import { t } from '@lingui/core/macro';
import { confirm } from '@tsynapse/ui';

const fullControl = t`Computers that this phone already allows get full control of it, without another question.`;

export function askToOpen(port: number, hasOtherModule: boolean): Promise<boolean> {
  return confirm({
    title: t`Open ADB to your tailnet?`,
    message: [
      t`This opens port ${port} with root, also after a restart, until you close it here.`,
      t`Every device on your tailnet can reach it.`,
      fullControl,
      t`The Wi-Fi can see that ADB runs, with the model and serial number of the phone.`,
      hasOtherModule
        ? t`The other module that opens ADB stays as it is.`
        : t`With Magisk, a small module of tsynapse opens it before you unlock the phone.`,
    ].join(' '),
    confirmLabel: t`Open the port`,
    icon: 'connect',
    because: 'access',
  });
}

export function askToLimit(port: number): Promise<boolean> {
  return confirm({
    title: t`Limit ADB to your tailnet?`,
    message: [
      t`This limits port ${port} to your tailnet and starts ADB again.`,
      fullControl,
      t`After a restart it can be open to every network for a quarter of an hour, until tsynapse limits it again.`,
    ].join(' '),
    confirmLabel: t`Limit the port`,
    icon: 'lock',
    because: 'access',
  });
}
