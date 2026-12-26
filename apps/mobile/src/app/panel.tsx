import { Redirect } from 'expo-router';

import { findShell } from '@/desktop/shell';
import { Panel } from '@/features/panel/panel';

export default function PanelPage() {
  return findShell() ? <Panel /> : <Redirect href="/copied" />;
}
