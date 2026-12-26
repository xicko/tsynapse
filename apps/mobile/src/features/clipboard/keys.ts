export const clipKeys = {
  lists: ['clips'],
  list: (search: string) => ['clips', search],
  pins: ['clip-pins'],
  remove: ['clips-remove'],
  unpin: ['clip-pins-remove'],
} as const;
