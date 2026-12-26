import { FieldNote } from '@tsynapse/ui';

import { useDesktopStore } from '@/desktop/desktop-store';

export function ClipboardProblem() {
  const problem = useDesktopStore(({ state }) => state?.clipboardProblem ?? undefined);
  return <FieldNote hint={problem} />;
}
