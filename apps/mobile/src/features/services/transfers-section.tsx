import { Group, Section, SwitchRow } from '@tsynapse/ui';

import type { ServiceSectionProps } from './permission-sections';
import { Hint } from './service-rows';

export function TransfersSection({ services, state, onChanged }: ServiceSectionProps) {
  const { largeFilesOverMobileData } = state;
  return (
    <Section label="File transfers">
      <Group>
        <SwitchRow
          label="Large files over mobile data"
          value={largeFilesOverMobileData}
          onChange={(on) => {
            services.letLargeFilesUseMobileData(on);
            onChanged();
          }}
        />
      </Group>
      <Hint>
        {largeFilesOverMobileData
          ? 'Files of any size use mobile data. When this is off, a transfer with more than 100 MB left waits for Wi-Fi.'
          : 'A transfer with more than 100 MB left waits for Wi-Fi. A metered Wi-Fi, such as a hotspot, counts as mobile data.'}
      </Hint>
    </Section>
  );
}
