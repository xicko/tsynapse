import type { ComponentProps } from 'react';
import { View } from 'react-native';

export function WebView(props: ComponentProps<typeof View>) {
  return <View testID="web view" {...props} />;
}
