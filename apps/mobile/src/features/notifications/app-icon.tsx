import { scale } from '@tsynapse/ui';
import { useState } from 'react';
import { Image } from 'react-native';
import { Text, View } from 'tamagui';

export const appIconSize = 36;
const rounded = scale.radius[3];

type AppIconProps = {
  readonly name: string;
  readonly url: string | undefined;
};

export function AppIcon({ name, url }: AppIconProps) {
  const [failedUrl, setFailedUrl] = useState<string>();
  if (url && url !== failedUrl) {
    return (
      <Image
        source={{ uri: url }}
        alt=""
        style={{ width: appIconSize, height: appIconSize, borderRadius: rounded }}
        onError={() => setFailedUrl(url)}
      />
    );
  }
  const [initial = ''] = name.trim();
  return (
    <View
      aria-hidden
      width={appIconSize}
      height={appIconSize}
      rounded={rounded}
      bg="$control"
      items="center"
      justify="center"
    >
      <Text fontSize={18} fontWeight="600" color="$color">
        {initial.toUpperCase()}
      </Text>
    </View>
  );
}
