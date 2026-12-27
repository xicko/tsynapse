export const clipKeys = {
  lists: ['clips'],
  list: (search: string, withPictures = false) => ['clips', search, withPictures],
  pins: ['clip-pins'],
  remove: ['clips-remove'],
  unpin: ['clip-pins-remove'],
} as const;
