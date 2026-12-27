import { reviewRequests } from './review-requests';

const some = (count: number) => Array.from({ length: count }, (_, index) => `id-${index}`);

test('more than the hub takes at once goes in several requests, and each one goes once', () => {
  const requests = reviewRequests({ ids: some(450) });
  expect(requests.map(({ ids }) => ids?.length)).toEqual([200, 200, 50]);
  expect(requests.flatMap(({ ids }) => ids)).toEqual(some(450));
});

test('what fits goes as it is', () => {
  for (const body of [{ ids: some(200) }, { contentIds: ['a'] }, { through: 'b' }]) {
    expect(reviewRequests(body)).toEqual([body]);
  }
});
