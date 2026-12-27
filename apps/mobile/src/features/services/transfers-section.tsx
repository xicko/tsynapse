import { t } from '@lingui/core/macro';
import { Group, SwitchRow } from '@tsynapse/ui';

import { explains } from '@/explained/explained-sheet';

import type { ServiceSectionProps } from './permission-sections';

export function TransfersSection({ services, state, onChanged }: ServiceSectionProps) {
  const { fetchesFiles, savesIntoFolders, largeFilesOverMobileData } = state;
  return (
    <Group>
      {savesIntoFolders ? (
        <SwitchRow
          label={t`Fetch sent files`}
          icon="download"
          value={fetchesFiles}
          onInfo={explains('files')}
          onChange={(on) => {
            services.setFetchesFiles(on);
            onChanged();
          }}
        />
      ) : null}
      <SwitchRow
        label={t`Large files anywhere`}
        icon="mobileData"
        hint={t`Over 100 MB on mobile data, too`}
        value={largeFilesOverMobileData}
        onChange={(on) => {
          services.letLargeFilesUseMobileData(on);
          onChanged();
        }}
      />
    </Group>
  );
}
