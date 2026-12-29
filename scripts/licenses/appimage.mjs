const terms = [
  'Apache-2.0',
  'Artistic-1.0-Perl',
  'BSD-3-Clause',
  'CC0-1.0',
  'GFDL-1.2-only',
  'GFDL-1.3-only',
  'GPL-1.0-only',
  'GPL-2.0-only',
  'GPL-3.0-only',
  'LGPL-2.0-only',
  'LGPL-2.1-only',
  'LGPL-3.0-only',
  'MPL-1.1',
  'MPL-2.0',
];

export function worksInAppImage(triple) {
  if (!triple.includes('linux')) return [];
  return [{ name: 'System libraries of the AppImage', terms: terms.join(' / '), texts: [] }];
}
