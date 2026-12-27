import { scale } from '@tsynapse/ui';
import {
  File,
  FileArchive,
  FileAudio,
  FileCode,
  FileImage,
  FileSpreadsheet,
  FileText,
  FileVideo,
} from '@tamagui/lucide-icons';
import { useState } from 'react';
import { View } from 'tamagui';

import { kindOf } from './file-kind';
import { Picture } from './view/picture';

export const badgeSize = scale.size[7];

const badges = {
  image: { icon: FileImage, color: '$infoText', bg: '$infoSurface' },
  video: { icon: FileVideo, color: '$violetText', bg: '$violetSurface' },
  audio: { icon: FileAudio, color: '$warningText', bg: '$warningSurface' },
  spreadsheet: { icon: FileSpreadsheet, color: '$successText', bg: '$successSurface' },
  archive: { icon: FileArchive, color: '$warningText', bg: '$warningSurface' },
  pdf: { icon: FileText, color: '$dangerText', bg: '$dangerSurface' },
  document: { icon: FileText, color: '$color', bg: '$field' },
  code: { icon: FileCode, color: '$cyanText', bg: '$cyanSurface' },
  other: { icon: File, color: '$color', bg: '$field' },
} as const;

export function IconBadge({ icon: Icon }: { readonly icon: typeof File }) {
  return (
    <View
      width={badgeSize}
      height={badgeSize}
      shrink={0}
      bg="$infoSurface"
      rounded="$3"
      items="center"
      justify="center"
    >
      <Icon size={scale.icon.large} color="$infoText" />
    </View>
  );
}

type FileBadgeProps = {
  readonly name: string;
  readonly mediaType?: string | undefined;
  readonly picture?: string | undefined;
  readonly isShortLived?: boolean;
};

export function FileBadge({ name, mediaType, picture, isShortLived = false }: FileBadgeProps) {
  const [failed, setFailed] = useState<string>();
  const { icon: Icon, color, bg } = badges[kindOf(name, mediaType)];
  return (
    <View
      width={badgeSize}
      height={badgeSize}
      shrink={0}
      bg={bg}
      rounded="$3"
      overflow="hidden"
      items="center"
      justify="center"
    >
      <Icon size={scale.icon.large} color={color} />
      {picture && picture !== failed ? (
        <Picture
          address={picture}
          label=""
          fit="cover"
          isShortLived={isShortLived}
          onFailed={() => setFailed(picture)}
        />
      ) : null}
    </View>
  );
}
