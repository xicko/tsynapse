import { useState } from 'react';
import { Image } from 'react-native';
import { Text, View } from 'tamagui';

const size = 40;
const rounded = 8;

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
        style={{ width: size, height: size, borderRadius: rounded }}
        onError={() => setFailedUrl(url)}
      />
    );
  }
  const [initial = ''] = name.trim();
  return (
    <View
      aria-hidden
      width={size}
      height={size}
      rounded={rounded}
      bg="$color5"
      items="center"
      justify="center"
    >
      <Text fontSize={18} fontWeight="600" color="$color11">
        {initial.toUpperCase()}
      </Text>
    </View>
  );
}
