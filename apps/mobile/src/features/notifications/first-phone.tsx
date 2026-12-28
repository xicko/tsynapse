import { t } from '@lingui/core/macro';
import { Button } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Platform } from 'react-native';

import { openSheet } from '@/sheets/open-sheet';

export function FirstPhone() {
  if (Platform.OS === 'android') {
    return (
      <Button shrink={0} onPress={() => router.push('/services')}>{t`Background services`}</Button>
    );
  }
  return (
    <Button
      shrink={0}
      onPress={() => void openSheet('add-device-sheet')}
    >{t`Connect another device`}</Button>
  );
}
