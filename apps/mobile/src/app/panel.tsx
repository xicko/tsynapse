import { Redirect } from 'expo-router';

import { findShell } from '@/desktop/shell';
import { ClipboardPanel } from '@/features/panel/clipboard-panel';

export default function PanelPage() {
  return findShell() ? <ClipboardPanel /> : <Redirect href="/copied" />;
}
