import { Asset } from 'expo-asset';
import { requireNativeView } from 'expo';
import { useEffect, useState } from 'react';
import type { ViewProps, ViewStyle } from 'react-native';

import { beat, columns, rows, type SpriteProps } from './sprite-sheet';

type OwnProps = Omit<SpriteProps, 'source' | 'size'> & {
  readonly uri: string | undefined;
  readonly columns: number;
  readonly rows: number;
  readonly beat: number;
};
type WithoutStyles<Props> = keyof Props & keyof ViewStyle extends never ? Props : never;
type NativeProps = WithoutStyles<OwnProps> & Pick<ViewProps, 'style'>;

const NativeSprite = requireNativeView<NativeProps>('TsynapseSprite');

function useFile(source: number): string | undefined {
  const asset = Asset.fromModule(source);
  const [loaded, setLoaded] = useState<Asset>();

  useEffect(() => {
    if (asset.localUri) return undefined;
    let isWanted = true;
    asset.downloadAsync().then(
      () => isWanted && setLoaded(asset),
      () => undefined,
    );
    return () => {
      isWanted = false;
    };
  }, [asset]);

  return asset.localUri ?? loaded?.localUri ?? undefined;
}

export function Sprite({ source, size, ...rest }: SpriteProps) {
  return (
    <NativeSprite
      {...rest}
      uri={useFile(source)}
      columns={columns}
      rows={rows}
      beat={beat}
      style={{ width: size, height: size }}
    />
  );
}
