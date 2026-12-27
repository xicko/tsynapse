import { t } from '@lingui/core/macro';
import { Upload } from '@tamagui/lucide-icons';
import { FloatingButton, FloatingButtons } from '@tsynapse/ui';

import { HeaderAction } from '@/navigation/header-action';
import { useHasSidebar } from '@/navigation/layout-store';

import { openUploadSheet } from './open-upload-sheet';

const upload = { label: t`Upload files`, icon: Upload, onPress: () => openUploadSheet() };

export function UploadButton() {
  if (useHasSidebar()) return <HeaderAction {...upload} />;
  return (
    <FloatingButtons>
      <FloatingButton {...upload} />
    </FloatingButtons>
  );
}
