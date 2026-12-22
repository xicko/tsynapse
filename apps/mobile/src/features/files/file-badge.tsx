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
import { View } from 'tamagui';

import { kindOf } from './file-kind';

const badges = {
  image: { icon: FileImage, color: '$blue10', bg: '$blue3' },
  video: { icon: FileVideo, color: '$violet10', bg: '$violet3' },
  audio: { icon: FileAudio, color: '$orange10', bg: '$orange3' },
  spreadsheet: { icon: FileSpreadsheet, color: '$green10', bg: '$green3' },
  archive: { icon: FileArchive, color: '$yellow10', bg: '$yellow3' },
  pdf: { icon: FileText, color: '$red10', bg: '$red3' },
  document: { icon: FileText, color: '$color11', bg: '$color3' },
  code: { icon: FileCode, color: '$cyan10', bg: '$cyan3' },
  other: { icon: File, color: '$color11', bg: '$color3' },
} as const;

type FileBadgeProps = {
  readonly name: string;
  readonly mediaType?: string | undefined;
};

export function FileBadge({ name, mediaType }: FileBadgeProps) {
  const { icon: Icon, color, bg } = badges[kindOf(name, mediaType)];
  return (
    <View width={40} height={40} shrink={0} bg={bg} rounded={8} items="center" justify="center">
      <Icon size={20} color={color} />
    </View>
  );
}
