import { t } from '@lingui/core/macro';
import type { PictureName } from '@tsynapse/ui';
import { Platform } from 'react-native';

import { findShell } from '@/desktop/shell';

type ThisDevice = {
  readonly title: string;
  readonly detail: string;
  readonly icon: PictureName;
};

const phone: ThisDevice = {
  title: t`This phone`,
  detail: t`Appearance, lock, permissions`,
  icon: 'phone',
};

const computer: ThisDevice = {
  title: t`This computer`,
  detail: t`Appearance, connection, clipboard`,
  icon: 'computer',
};

const browser: ThisDevice = {
  title: t`This browser`,
  detail: t`Appearance and language`,
  icon: 'browser',
};

export function thisDevice(): ThisDevice {
  if (findShell()) return computer;
  return Platform.OS === 'web' ? browser : phone;
}
