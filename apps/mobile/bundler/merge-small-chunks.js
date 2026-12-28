const priceOfARequest = 40_000;

const sizeOf = (modules) => {
  let size = 0;
  for (const { output } of modules) {
    for (const { type, data } of output) if (type.startsWith('js/')) size += data.code.length;
  }
  return size;
};

const countOf = (bits) => bits.toString(2).replaceAll('0', '').length;

function gainOf(one, other) {
  const inBoth = countOf(one.ownerEntries & other.ownerEntries);
  if (inBoth === 0) return 0;
  const withoutOther = countOf(one.ownerEntries) - inBoth;
  const withoutOne = countOf(other.ownerEntries) - inBoth;
  return inBoth * priceOfARequest - withoutOther * other.size - withoutOne * one.size;
}

const smallestFirst = (one, other) =>
  one.size - other.size || (one.ownerEntries < other.ownerEntries ? -1 : 1);

function bestPartner(chunk, others) {
  let best;
  let most = 0;
  for (const other of others) {
    const gain = gainOf(chunk, other);
    if (gain > most) [best, most] = [other, gain];
  }
  return best;
}

function together(one, other) {
  const [first, second] = one.ownerEntries < other.ownerEntries ? [one, other] : [other, one];
  return {
    ownerEntries: one.ownerEntries | other.ownerEntries,
    modules: new Set([...first.modules, ...second.modules]),
    size: one.size + other.size,
  };
}

function mergeSmallChunks(chunks) {
  let waiting = chunks.map((chunk) => ({ ...chunk, size: sizeOf(chunk.modules) }));
  const settled = [];
  while (waiting.length > 0) {
    const [chunk, ...others] = waiting.sort(smallestFirst);
    const partner = bestPartner(chunk, [...others, ...settled]);
    if (!partner) {
      settled.push(chunk);
      waiting = others;
      continue;
    }
    const merged = together(chunk, partner);
    const isApart = (one) => one !== partner && one.ownerEntries !== merged.ownerEntries;
    const same = [...others, ...settled].filter((one) => one !== partner && !isApart(one));
    waiting = [...others.filter(isApart), same.reduce(together, merged)];
    settled.splice(0, settled.length, ...settled.filter(isApart));
  }
  return settled
    .sort((one, other) => (one.ownerEntries < other.ownerEntries ? -1 : 1))
    .map(({ ownerEntries, modules }) => ({ ownerEntries, modules }));
}

module.exports = { mergeSmallChunks };
