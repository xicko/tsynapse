export const hubNeedsUpdate = {
  title: 'The hub needs an update',
  message: 'Install the newest release on the computer of the hub.',
};

export const computerNeedsUpdate = (computer: string) => ({
  title: `${computer} needs an update`,
  message: 'See its page under Devices.',
});

export const hubTooOld = 'The hub needs an update for this.';
export const computerTooOld = 'Update tsynapse on this computer to see this.';
