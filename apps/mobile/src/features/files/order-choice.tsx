import { t } from '@lingui/core/macro';
import { ChoiceGroup } from '@tsynapse/ui';

import type { FileOrder } from './keys';

const orders = [
  { value: 'size', label: t`Largest` },
  { value: 'oldest', label: t`Oldest` },
  { value: 'newest', label: t`Newest` },
] as const;

type OrderChoiceProps = {
  readonly order: FileOrder;
  readonly onOrder: (order: FileOrder) => void;
};

export function OrderChoice({ order, onOrder }: OrderChoiceProps) {
  return <ChoiceGroup label={t`Show first`} choices={orders} selected={order} onSelect={onOrder} />;
}
