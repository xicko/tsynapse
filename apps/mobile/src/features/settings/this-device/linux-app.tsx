import { t } from '@lingui/core/macro';
import { Group, Section, Text } from '@tsynapse/ui';

import { useReleasedApps } from '@/releases/released-apps';

import { OfferedApp } from './offered-app';

const processors = [
  { inBrowser: 'x86_64', arch: 'amd64' },
  { inBrowser: 'aarch64', arch: 'arm64' },
];

function linuxHere(): string | undefined {
  const { userAgent } = navigator;
  if (!userAgent.includes('Linux') || userAgent.includes('Android')) return undefined;
  return processors.find(({ inBrowser }) => userAgent.includes(inBrowser))?.arch;
}

export function LinuxApp() {
  const processor = linuxHere();
  const { data } = useReleasedApps(processor !== undefined);
  const ofBundle = (wanted: string) =>
    data?.apps?.find(
      ({ os, arch, bundle }) => os === 'linux' && arch === processor && bundle === wanted,
    );
  const deb = ofBundle('deb');
  const image = ofBundle('appimage');
  if (!data || (!deb && !image)) return null;
  return (
    <Section label={t`Desktop app`}>
      <Group>
        {deb ? (
          <OfferedApp
            title={t`For Debian and Ubuntu`}
            icon="download"
            app={deb}
            version={data.version}
          />
        ) : null}
        {image ? (
          <OfferedApp
            title={t`For any other Linux`}
            icon="download"
            app={image}
            version={data.version}
          />
        ) : null}
      </Group>
      {image ? (
        <Text px="$1" fontSize="$2" color="$textMuted">
          {t`Allow the AppImage to run as a program, then open it.`}
        </Text>
      ) : null}
    </Section>
  );
}
