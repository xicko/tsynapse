import { Group, Section, SwitchRow } from '@tsynapse/ui';

import { explains } from '@/explained/explained-sheet';

import type { ServiceSectionProps } from './permission-sections';

export function TransfersSection({ services, state, onChanged }: ServiceSectionProps) {
  const { fetchesFiles, savesIntoFolders, largeFilesOverMobileData } = state;
  return (
    <Section label="File transfers">
      <Group>
        {savesIntoFolders ? (
          <SwitchRow
            label="Fetch files sent to this phone"
            value={fetchesFiles}
            onInfo={explains('files')}
            onChange={(on) => {
              services.setFetchesFiles(on);
              onChanged();
            }}
          />
        ) : null}
        <SwitchRow
          label="Files over 100 MB on mobile data"
          value={largeFilesOverMobileData}
          onChange={(on) => {
            services.letLargeFilesUseMobileData(on);
            onChanged();
          }}
        />
      </Group>
    </Section>
  );
}
