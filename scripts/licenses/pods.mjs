import { readFileSync } from 'node:fs';

const names = new Map([
  ['Apache 2.0', 'Apache-2.0'],
  ['Apache License, Version 2.0', 'Apache-2.0'],
  ['BSD 2-clause', 'BSD-2-Clause'],
]);

export function worksInIphone(pods) {
  if (pods.length === 0) throw new Error('CocoaPods names no library of the iPhone app');
  return pods.map(({ name, version, license, source, file }) => {
    const terms = names.get(license?.type) ?? license?.type;
    if (!terms) throw new Error(`${name} in the iPhone app names no license`);
    const text = license.text ?? (file ? readFileSync(file, 'utf8') : '');
    return { name, version, terms, source, texts: text.trim() ? [text.trim()] : [] };
  });
}
