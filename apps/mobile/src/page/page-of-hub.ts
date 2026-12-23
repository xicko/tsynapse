import { Platform } from 'react-native';

import { findShell } from '@/desktop/shell';

export function isPageOfHub(hubUrl: string | null): boolean {
  if (Platform.OS !== 'web' || findShell()) return false;
  return window.location.origin === hubUrl;
}
