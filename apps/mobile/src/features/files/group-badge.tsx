import type { FileGroup } from '@tsynapse/api';
import { Folder } from '@tamagui/lucide-icons';
import { oneOff } from '@tsynapse/ui';
import { useState } from 'react';
import { View } from 'tamagui';

import { useHubAddress } from '@/hub/use-hub-address';

import { badgeSize } from './file-badge';
import { thumbnailAddress } from './view/addresses';
import { Picture } from './view/picture';

const half = oneOff(0.5, 'two pictures share the line between them');
const shares = ['100%', '100%', '50%', '50%', '50%'] as const;

type SmallPictureProps = {
  readonly address: string;
  readonly alone: boolean;
  readonly onFailed: () => void;
};

function SmallPicture({ address, alone, onFailed }: SmallPictureProps) {
  return (
    <View width={alone ? '100%' : '50%'} height="100%" borderWidth={half} borderColor="$surface">
      <Picture address={address} label="" fit="cover" onFailed={onFailed} />
    </View>
  );
}

export function GroupBadge({ previews }: Pick<FileGroup, 'previews'>) {
  const hubAddress = useHubAddress();
  const [failed, setFailed] = useState<readonly string[]>([]);
  const shown = previews
    .map((fileId) => thumbnailAddress(hubAddress, fileId))
    .filter((address) => !failed.includes(address))
    .slice(0, 4);
  const rows = [shown.slice(0, 2), shown.slice(2)].filter((row) => row.length > 0);
  return (
    <View
      width={badgeSize}
      height={badgeSize}
      shrink={0}
      bg="$infoSurface"
      rounded="$3"
      overflow="hidden"
      items="center"
      justify="center"
    >
      {rows.length === 0 ? <Folder size="$icon.large" color="$infoText" /> : null}
      {rows.map((row) => (
        <View key={row[0]} flexDirection="row" width="100%" height={shares[shown.length]}>
          {row.map((address) => (
            <SmallPicture
              key={address}
              address={address}
              alone={row.length === 1}
              onFailed={() => setFailed((before) => [...before, address])}
            />
          ))}
        </View>
      ))}
    </View>
  );
}
