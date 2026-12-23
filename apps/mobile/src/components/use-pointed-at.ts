type PointedAt = { readonly shown: boolean; readonly watch: object };

const always: PointedAt = { shown: true, watch: {} };

export function usePointedAt(): PointedAt {
  return always;
}
