import { standardTexts } from './texts.mjs';

const line = '-'.repeat(72);

function described({ name, version, terms, source }) {
  return [name, version, terms && `(${terms})`, source].filter(Boolean).join(' ');
}

export function describeWorks(works) {
  const worksOf = new Map();
  for (const work of works) {
    const own = work.texts.length > 0 ? work.texts : standardTexts(work.terms);
    for (const text of new Set(own.length > 0 ? own : ['Its package brings no text.'])) {
      if (!worksOf.has(text)) worksOf.set(text, new Set());
      worksOf.get(text).add(described(work));
    }
  }
  return [...worksOf]
    .map(([text, names]) => `${line}\n${[...names].sort().join('\n')}\n\n${text}\n`)
    .sort()
    .join('\n');
}
