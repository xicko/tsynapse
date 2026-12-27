import { getCSSStylesAtomic } from 'tamagui';

const faded = { opacity: 0.35 };

test('a style value has one rule, for all parts that use it', () => {
  const [first] = getCSSStylesAtomic({ ...faded });
  const [second] = getCSSStylesAtomic({ ...faded });
  expect(second).toBe(first);
});

test('a state and a width have rules of their own', () => {
  const [hovered] = getCSSStylesAtomic({ hoverStyle: faded });
  const [wide] = getCSSStylesAtomic({ $md: faded });
  const [plain] = getCSSStylesAtomic({ ...faded });
  expect(hovered).toEqual([
    'opacity',
    0.35,
    expect.stringContaining('-0hover-'),
    'hover',
    expect.anything(),
  ]);
  expect(wide?.[0]).toBe('$md');
  expect(plain?.[0]).toBe('opacity');
});
