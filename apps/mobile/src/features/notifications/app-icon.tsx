import { scale, Text } from '@tsynapse/ui';
import { useState } from 'react';
import { Image } from 'react-native';
import { View } from 'tamagui';

export const appIconSize = scale.size[7];

type AppIconProps = {
  readonly name: string;
  readonly url: string | undefined;
};

export function AppIcon({ name, url }: AppIconProps) {
  return <Avatar square name={name} picture={url} />;
}
