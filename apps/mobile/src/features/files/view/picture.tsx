import { motion } from '@tsynapse/ui';
import { Image } from 'expo-image';
import { StyleSheet } from 'react-native';
import { useReducedMotion } from 'react-native-reanimated';

import type { PictureProps } from './picture-props';

export function Picture({ address, label, fit, isShortLived, onFailed, onShown }: PictureProps) {
  return (
    <Image
      source={{ uri: address }}
      alt={label}
      contentFit={fit}
      transition={useReducedMotion() ? 0 : motion.standard}
      recyclingKey={address}
      cachePolicy={isShortLived ? 'memory' : 'disk'}
      style={StyleSheet.absoluteFill}
      onError={onFailed}
      onLoad={onShown}
    />
  );
}
