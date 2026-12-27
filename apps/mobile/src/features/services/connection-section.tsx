import { t } from '@lingui/core/macro';
import { Group, Reveal, SwitchRow } from '@tsynapse/ui';

import { explains } from '@/explained/explained-sheet';

import type { ServiceSectionProps } from './permission-sections';

export function ConnectionSection({ services, state, onChanged }: ServiceSectionProps) {
  const { connectionService, connectionNotices } = state;
  return (
    <Group>
      <SwitchRow
        label={t`Stay connected`}
        icon="connect"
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
