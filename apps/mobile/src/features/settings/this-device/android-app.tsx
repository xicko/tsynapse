import { t } from '@lingui/core/macro';
import { Group, Section, Text } from '@tsynapse/ui';

import { useReleasedApps } from '@/releases/released-apps';

import { OfferedApp } from './offered-app';

export function AndroidApp() {
  const { data } = useReleasedApps();
  const app = data?.apps?.find(({ os, bundle }) => os === 'android' && bundle === 'apk');
  if (!data || !app) return null;
  return (
    <Section label={t`Android app`}>
      <Group>
        <OfferedApp title={t`Get the Android app`} icon="phone" app={app} version={data.version} />
      </Group>
      <Text px="$1" fontSize="$2" color="$textMuted">
        {t`Open this page on the phone and install the file.`}
      </Text>
    </Section>
  );
}
