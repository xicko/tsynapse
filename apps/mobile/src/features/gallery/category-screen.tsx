import { router, useLocalSearchParams } from 'expo-router';

import { BesideList } from '@/navigation/details/beside-list';

import { useBarChoice } from './bar-choice';
import { CategoryPage } from './category-page';

const listPath = '/settings/components';

export function CategoryScreen() {
  const { category, view } = useLocalSearchParams<{ category: string; view?: string }>();
  const choice = useBarChoice();
  return (
    <BesideList list={listPath} itemId={category} view={view}>
      <CategoryPage
        categoryId={category}
        component={view}
        choice={choice}
        leave={() => router.dismissTo(listPath)}
      />
    </BesideList>
  );
}
