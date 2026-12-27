import { t } from '@lingui/core/macro';
type SwitchState = { readonly saving?: boolean; readonly hint?: string };

export function switchState(unsaved: boolean, waits: boolean): SwitchState {
  if (!unsaved) return {};
  return waits ? { hint: t`Waits for the hub` } : { saving: true };
}
