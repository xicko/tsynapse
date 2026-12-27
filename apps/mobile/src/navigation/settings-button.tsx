import { t } from '@lingui/core/macro';
import { Settings } from '@tamagui/lucide-icons';
import { HeaderButton, scale } from '@tsynapse/ui';
import { router } from 'expo-router';
import { View } from 'tamagui';

import { NoticeMark } from './notice-mark';
import { useProblemNotice } from './use-notices';

const iconSize = scale.icon.large;

export function SettingsButton() {
  const notice = useProblemNotice();
  return (
    <View>
      <HeaderButton
        label={[t`Settings`, notice?.text].filter(Boolean).join(', ')}
        icon={Settings}
        onPress={() => router.push('/settings')}
      />
      <View
        position="absolute"
        t={0}
        l={0}
        r={0}
        b={0}
        items="center"
        justify="center"
        pointerEvents="none"
      >
        <View width={iconSize} height={iconSize}>
          <NoticeMark notice={notice} />
        </View>
      </View>
    </View>
  );
}
