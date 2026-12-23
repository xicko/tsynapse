import { Badge } from '@tsynapse/ui';

export function OnlineBadge({ online }: { readonly online: boolean }) {
  return <Badge tone={online ? 'success' : 'neutral'}>{online ? 'Online' : 'Offline'}</Badge>;
}

export function Flag({ label }: { readonly label: string }) {
  return <Badge tone="accent">{label}</Badge>;
}
