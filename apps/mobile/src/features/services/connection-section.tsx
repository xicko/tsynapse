import { Group, SwitchRow } from '@tsynapse/ui';

import { explains } from '@/explained/explained-sheet';

import type { ServiceSectionProps } from './permission-sections';

export function ConnectionSection({ services, state, onChanged }: ServiceSectionProps) {
  const { connectionService, connectionNotices } = state;
  return (
    <Group>
      <SwitchRow
        label="Keep this phone connected"
        value={connectionService}
        onInfo={explains('connection')}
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
  );
}
