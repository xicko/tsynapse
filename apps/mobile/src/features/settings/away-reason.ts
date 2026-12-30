import { t } from '@lingui/core/macro';

const reasons: Readonly<Record<string, string>> = {
  'Tailscale does not run on this computer. Start it and log in there': t`Tailscale does not run here. Start it and log in.`,
  'Tailscale is not logged in on this computer. Log in there': t`Tailscale is not logged in here. Log in to it.`,
  'an administrator of the tailnet has to approve this computer in Tailscale': t`An administrator of the tailnet has to approve this computer in Tailscale.`,
  'Tailscale is turned off on this computer. Connect it': t`Tailscale is turned off here. Connect it.`,
  'Tailscale is not connected on this computer yet': t`Tailscale is not connected here yet.`,
};

export const awayReason = (reason: string) => reasons[reason] ?? reason;
