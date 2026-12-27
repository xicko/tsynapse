import { t } from '@lingui/core/macro';
import { Group, Row } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Platform } from 'react-native';

import { useBrowserOnIphone } from '@/features/services/use-browser-on-iphone';

function PushMessages() {
  return (
    <Group>
      <Row title={t`Push messages`} icon="push" onPress={() => router.push('/services')} />
    </Group>
  );
}

function InBrowser() {
  return useBrowserOnIphone() ? <PushMessages /> : null;
}

export function PushMessagesRow() {
  if (Platform.OS === 'web') return <InBrowser />;
  return Platform.OS === 'ios' ? <PushMessages /> : null;
}
