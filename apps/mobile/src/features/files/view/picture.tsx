import { motion } from '@tsynapse/ui';
import { Image } from 'expo-image';
import { StyleSheet } from 'react-native';

import type { PictureProps } from './picture-props';

export function Picture({ address, label, fit, onFailed }: PictureProps) {
  return (
    <Image
      source={{ uri: address }}
      alt={label}
      contentFit={fit}
      transition={motion.standard}
      recyclingKey={address}
      style={StyleSheet.absoluteFill}
      onError={onFailed}
    />
  );
}
