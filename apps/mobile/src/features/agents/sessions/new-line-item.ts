import { t } from '@lingui/core/macro';
import { CornerDownLeft } from '@tamagui/lucide-icons';
import { afterTwoFrames, beginLine, type MenuItem } from '@tsynapse/ui';

import { newLineWhereEnterSends } from '@/keyboard/new-line-keys';

export const newLineItem = (focusField: () => void): MenuItem => ({
  name: 'new-line',
  label: t`New line`,
  icon: CornerDownLeft,
  ...newLineWhereEnterSends(),
  run: () => {
    afterTwoFrames(() => {
      focusField();
      beginLine();
    });
  },
});
