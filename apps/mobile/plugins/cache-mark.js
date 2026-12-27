const { withDangerousMod } = require('expo/config-plugins');

async function mark(change) {
  const { markAsCache } = await import('../../../scripts/mark-cache.mjs');
  markAsCache(change.modRequest.platformProjectRoot);
  return change;
}

module.exports = (config) =>
  ['android', 'ios'].reduce((marked, system) => withDangerousMod(marked, [system, mark]), config);
