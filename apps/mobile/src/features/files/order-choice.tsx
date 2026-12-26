import { ChoiceGroup } from '@tsynapse/ui';

import type { FileOrder } from './keys';

const orders = [
  { value: 'size', label: 'Largest' },
  { value: 'oldest', label: 'Oldest' },
  { value: 'newest', label: 'Newest' },
] as const;

type OrderChoiceProps = {
  readonly order: FileOrder;
  readonly onOrder: (order: FileOrder) => void;
};

export function OrderChoice({ order, onOrder }: OrderChoiceProps) {
  return <ChoiceGroup label="Show first" choices={orders} selected={order} onSelect={onOrder} />;
}
