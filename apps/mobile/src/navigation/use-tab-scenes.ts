import { motion } from '@tsynapse/ui';
import { useState } from 'react';
import { Platform, type StyleProp, type ViewStyle } from 'react-native';

const hiddenAfterFading = {
  visibility: 'hidden',
  contentVisibility: 'hidden',
  transitionProperty: 'visibility, content-visibility',
  transitionDelay: `${motion.standard}ms`,
  transitionBehavior: 'allow-discrete',
} as object;

type Tab = { readonly route: { readonly name: string } };

export function useTabScenes() {
  const [shown, setShown] = useState<string>();
  const isLeft = ({ route }: Tab) =>
    Platform.OS === 'web' && shown !== undefined && shown !== route.name;
  return {
    hearTabs: ({ route }: Tab) => ({ focus: () => setShown(route.name) }),
    sceneOf: (tab: Tab, paddingBottom = 0): StyleProp<ViewStyle> => [
      { paddingBottom },
      isLeft(tab) && hiddenAfterFading,
    ],
  };
}
