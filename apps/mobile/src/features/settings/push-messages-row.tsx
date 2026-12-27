import { t } from '@lingui/core/macro';
import { Row } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Platform } from 'react-native';

import { useBrowserOnIphone } from '@/features/services/use-browser-on-iphone';

function PushMessages() {
  return (
    <Row title={t`Push messages`} icon="notifications" onPress={() => router.push('/services')} />
  );
}

function InBrowser() {
  return useBrowserOnIphone() ? <PushMessages /> : null;
}

export function PushMessagesRow() {
  if (Platform.OS === 'web') return <InBrowser />;
  return Platform.OS === 'ios' ? <PushMessages /> : null;
}
