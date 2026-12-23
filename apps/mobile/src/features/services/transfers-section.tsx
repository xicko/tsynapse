import { Group, Section, SwitchRow } from '@tsynapse/ui';

import type { ServiceSectionProps } from './permission-sections';
import { Hint } from './service-rows';

function FetchSwitch({ services, state, onChanged }: ServiceSectionProps) {
  const { fetchesFiles, savesIntoFolders } = state;
  if (!savesIntoFolders) return null;
  return (
    <>
      <Group>
        <SwitchRow
          label="Fetch files sent to this phone"
          value={fetchesFiles}
          onChange={(on) => {
            services.setFetchesFiles(on);
            onChanged();
          }}
        />
      </Group>
      <Hint>
        {fetchesFiles
          ? 'Your other devices can choose this phone when they send a file. It arrives by itself, also with the app closed: pictures in Pictures/tsynapse, videos in Movies/tsynapse and the rest in Download/tsynapse.'
          : 'Your other devices cannot choose this phone when they send a file.'}
      </Hint>
    </>
  );
}

export function TransfersSection(props: ServiceSectionProps) {
  const { services, state, onChanged } = props;
  const { largeFilesOverMobileData } = state;
  return (
    <Section label="File transfers">
      <FetchSwitch {...props} />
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
