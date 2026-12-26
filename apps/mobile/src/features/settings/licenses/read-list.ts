export type Library = {
  readonly name: string;
  readonly terms: string | undefined;
  readonly source: string | undefined;
  readonly texts: readonly string[];
};

const line = `\n${'-'.repeat(72)}\n`;
const heading = /^(\S.*?)(?: \((.+)\))?(?: (https?:\/\/\S+))?$/;

const letters = (name: string) => name.replace(/^@/, '').toLowerCase();

function byName(one: Library, other: Library): number {
  return letters(one.name) < letters(other.name) ? -1 : 1;
}

export function readList(list: string): readonly Library[] {
  const [own = '', ...parts] = `\n${list}`.split(line);
  const found = new Map<string, { library: Library; texts: string[] }>();
  for (const part of parts) {
    const end = part.indexOf('\n\n');
    const text = part.slice(end).trim();
    for (const said of part.slice(0, end).split('\n')) {
      const [, name = said, terms, source] = heading.exec(said) ?? [];
      const known = found.get(said);
      if (known) known.texts.push(text);
      else {
        const texts = [text];
        found.set(said, { library: { name, terms, source, texts }, texts });
      }
    }
  }
  const libraries = [...found.values()].map(({ library }) => library).sort(byName);
  const tsynapse = { name: 'tsynapse', terms: 'MIT', source: undefined, texts: [own.trim()] };
  return [tsynapse, ...libraries];
}

const brokenLine = /(\S.{50,})\n(?=[^\s*•\-\d(])(?!copyright)/gi;

export function withoutBrokenLines(text: string): string {
  return text.replace(brokenLine, '$1 ');
}

export function withWords(libraries: readonly Library[], words: string): readonly Library[] {
  const wanted = words.toLowerCase().split(/\s+/).filter(Boolean);
  return libraries.filter(({ name, terms = '' }) => {
    const text = `${name} ${terms}`.toLowerCase();
    return wanted.every((word) => text.includes(word));
  });
}
