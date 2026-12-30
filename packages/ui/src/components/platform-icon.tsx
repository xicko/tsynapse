import { Image, type ImageSourcePropType } from 'react-native';
import { useThemeName } from 'tamagui';

import androidIcon from '../../assets/images/android600.png';
import appleIcon from '../../assets/images/apple600.png';
import appleDarkIcon from '../../assets/images/apple600dark.png';
import linuxIcon from '../../assets/images/linux600.png';
import windowsIcon from '../../assets/images/windows600.png';

type PlatformIconProps = {
  readonly platform: string | undefined;
  readonly size?: number;
};

function iconFor(platform: string, onDark: boolean): ImageSourcePropType | undefined {
  switch (platform.toLowerCase()) {
    case 'windows':
      return windowsIcon;
    case 'macos':
    case 'ios':
    case 'tvos':
    case 'darwin':
      return onDark ? appleDarkIcon : appleIcon;
    case 'android':
      return androidIcon;
    case 'linux':
      return linuxIcon;
    default:
      return undefined;
  }
}

const names: Readonly<Record<string, string>> = {
  windows: 'Windows',
  macos: 'macOS',
  darwin: 'macOS',
  ios: 'iOS',
  tvos: 'tvOS',
  android: 'Android',
  linux: 'Linux',
};

export function PlatformIcon({ platform = '', size = 24 }: PlatformIconProps) {
  const themeName = useThemeName();
  const source = iconFor(platform, themeName.startsWith('dark'));
  if (!source) return null;
  return (
    <Image
      source={source}
      style={{ width: size, height: size }}
      alt={names[platform.toLowerCase()] ?? platform}
    />
  );
}
