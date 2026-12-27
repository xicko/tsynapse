import { t } from '@lingui/core/macro';
import { Button, EmptyState } from '@tsynapse/ui';
import { router } from 'expo-router';
import { View } from 'tamagui';

import { useWindowTitle } from '@/navigation/use-window-title';

const title = t`There is nothing here`;

export default function NotFound() {
  useWindowTitle(title, true);
  return (
    <View role="main" flex={1}>
      <EmptyState isPage title={title} message={t`The link may be old or mistyped.`}>
        <Button onPress={() => router.replace('/')}>{t`Go to devices`}</Button>
      </EmptyState>
    </View>
  );
}
