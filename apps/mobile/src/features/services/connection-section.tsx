import { t } from '@lingui/core/macro';
import { Group, Reveal, SwitchRow } from '@tsynapse/ui';

import { explains } from '@/explained/explained-sheet';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import type { ServiceSectionProps } from './permission-sections';

export function ConnectionSection({ services, state, onChanged }: ServiceSectionProps) {
  const now = useNow();
  const { connectionService, connectionNotices, root } = state;
  const helped = root?.done.findLast(({ deed }) => deed === 'tailscale-started');
  return (
    <Group>
      <SwitchRow
        label="Keep this phone connected"
        hint={helped ? `Tailscale started again, ${clockTime(helped.at, now)}` : undefined}
        value={connectionService}
        onInfo={explains('connection')}
        onChange={(on) => {
          services.setConnectionService(on);
          onChanged();
        }}
      />
      <Reveal open={connectionService}>
        <SwitchRow
          label={t`Tell when it is lost`}
          icon="notConnected"
          value={connectionNotices}
          onChange={(on) => {
            services.setConnectionNotices(on);
            onChanged();
          }}
        />
      </Reveal>
    </Group>
  );
}
