import { t } from '@lingui/core/macro';
export const hubNeedsUpdate = {
  title: t`The hub needs an update`,
  message: t`Install the newest release on the computer of the hub.`,
};

export const computerNeedsUpdate = (computer: string) => ({
  title: t`${computer} needs an update`,
  message: t`Open it under Devices.`,
});

export const hubTooOld = t`The hub needs an update for this.`;
export const computerTooOld = t`Update tsynapse on this computer to see this.`;
