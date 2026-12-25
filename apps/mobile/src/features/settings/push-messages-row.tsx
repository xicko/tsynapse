import { Bell } from '@tamagui/lucide-icons';
import { Row } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Platform } from 'react-native';

import { useBrowserOnIphone } from '@/features/services/use-browser-on-iphone';

function PushMessages() {
  return <Row title="Push Messages" icon={Bell} onPress={() => router.push('/services')} />;
}

function InBrowser() {
  return useBrowserOnIphone() ? <PushMessages /> : null;
}

export function PushMessagesRow() {
  if (Platform.OS === 'web') return <InBrowser />;
  return Platform.OS === 'ios' ? <PushMessages /> : null;
}
