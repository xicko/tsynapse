import { Group, Section, SwitchRow } from '@tsynapse/ui';

import type { ServiceSectionProps } from './permission-sections';
import { Hint } from './service-rows';

function connectionHint(on: boolean, canConnect: boolean): string {
  if (!canConnect)
    return on ? 'About every 15 minutes it looks for the hub.' : 'Nothing looks for the hub.';
  return on
    ? 'About every 15 minutes it looks for the hub and connects Tailscale when the hub is not there.'
    : 'Tailscale is not connected again when the hub cannot be reached.';
}

export function ConnectionSection({ services, state, onChanged }: ServiceSectionProps) {
  const { connectionService, connectionNotices, tailscaleInstalled } = state;
  return (
    <Section label="Connection service">
      <Group>
        <SwitchRow
          label="Keep this phone connected"
          value={connectionService}
          onChange={(on) => {
            services.setConnectionService(on);
            onChanged();
          }}
        />
        {connectionService ? (
          <SwitchRow
            label="Tell me when the hub is lost"
            value={connectionNotices}
            onChange={(on) => {
              services.setConnectionNotices(on);
              onChanged();
            }}
          />
        ) : null}
      </Group>
      <Hint>{connectionHint(connectionService, tailscaleInstalled)}</Hint>
    </Section>
  );
}
