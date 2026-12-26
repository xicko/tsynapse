import type { DesktopShell, DesktopState } from '@/desktop/desktop-shell';

export type PanelShortcutProps = {
  readonly shell: DesktopShell;
  readonly state: DesktopState;
};

export function PanelShortcut(_: PanelShortcutProps) {
  return null;
}
