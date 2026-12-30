const { readFileSync, writeFileSync } = require('node:fs');
const { join } = require('node:path');

const { withDangerousMod } = require('expo/config-plugins');

const underline = /<item\b([^>]*?)\s+android:drawable="(@drawable\/abc_textfield_\w+)"\s*\/>/g;
const unseen = 'android:alpha="0"';

function hideUnderline(change) {
  const resources = join(change.modRequest.platformProjectRoot, 'app/src/main/res');
  const path = join(resources, 'drawable', 'rn_edit_text_material.xml');
  const before = readFileSync(path, 'utf8');
  if (before.includes(unseen)) return change;
  const after = before
    .replace(/<!--[^]*?-->\s*/g, '')
    .replace(underline, `<item$1><nine-patch android:src="$2" ${unseen}/></item>`);
  if (!after.includes(unseen)) {
    throw new Error(
      'Expo draws the line below a field in another way now. See plugins/plain-fields.js',
    );
  }
  writeFileSync(path, after);
  return change;
}

module.exports = (config) => withDangerousMod(config, ['android', hideUnderline]);
