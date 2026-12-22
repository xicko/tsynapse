import { EmptyState } from '@tsynapse/ui';

export function ComingLater({ feature }: { readonly feature: string }) {
  return (
    <EmptyState
      title={`${feature}: not here yet`}
      message="This screen comes in a later pull request."
    />
  );
}
