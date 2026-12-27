const shows = {
  buttons: 'IconButton',
  fields: 'TextBox',
  choices: 'RadioTile',
  dates: 'TimeSpanField',
  rows: 'InfoRow',
  tabs: 'Breadcrumb',
  charts: 'DataTable',
  messages: 'StaleNotice',
  sheets: 'showMenu',
  marks: 'PlatformIcon',
  agents: 'SessionCard',
  movement: 'SmoothHeight',
};

export const categories = Object.keys(shows);

export const galleryPages = categories.map((id) => ({
  name: `components-${id}`,
  path: `/settings/components/${id}`,
  shows: shows[id],
}));
