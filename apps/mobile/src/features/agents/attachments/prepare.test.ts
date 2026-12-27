import { largestFile, largestPicture } from './attachment';
import type { Content, PictureFormat } from './on-device/types';
import { NotAttachedError, prepare } from './prepare';

type Size = { readonly width: number; readonly height: number };

const saved: PictureFormat[] = [];
const discarded: string[] = [];

function content(
  mediaType: string | undefined,
  sizeBytes: number,
  size?: Size,
  made: Partial<Record<PictureFormat, number>> = {},
): Content {
  return {
    mediaType,
    sizeBytes,
    draw: (longest) => {
      if (!size) return Promise.reject(new Error('It cannot be decoded.'));
      const scale = Math.min(longest / Math.max(size.width, size.height), 1);
      return Promise.resolve({
        width: Math.round(size.width * scale),
        height: Math.round(size.height * scale),
        save: (format) => {
          saved.push(format);
          return Promise.resolve(content(`image/${format}`, made[format] ?? 900_000));
        },
        release: () => undefined,
      });
    },
    keep: () => Promise.resolve(),
    discard: () => void discarded.push(mediaType ?? ''),
  };
}

beforeEach(() => {
  saved.length = 0;
  discarded.length = 0;
});

test('a picture that is small enough goes as it is', async () => {
  const picked = {
    name: 'a.png',
    content: content('image/png', 5_000, { width: 800, height: 20 }),
  };
  expect(await prepare(picked)).toBe(picked);
  expect(saved).toEqual([]);
});

test('a large photo becomes a smaller JPEG, and the large one is thrown away', async () => {
  const large = content('image/jpeg', 9_000_000, { width: 4_000, height: 3_000 });
  const made = await prepare({ name: 'IMG_1.JPEG', content: large });
  expect(made).toMatchObject({ name: 'IMG_1.jpg', content: { mediaType: 'image/jpeg' } });
  expect(discarded).toEqual(['image/jpeg']);
});

test('a photo with few pixels and many bytes is written again', async () => {
  const heavy = content('image/jpeg', largestPicture + 1, { width: 1_500, height: 1_500 });
  await prepare({ name: 'a.jpg', content: heavy });
  expect(saved).toEqual(['jpeg']);
});

test('HEIC becomes JPEG, also when the browser does not know its type', async () => {
  const size = { width: 600, height: 400 };
  const known = await prepare({ name: 'IMG_2.HEIC', content: content('image/heic', 9_000, size) });
  const unknown = await prepare({ name: 'IMG_3.heic', content: content(undefined, 9_000, size) });
  expect(known).toMatchObject({ name: 'IMG_2.jpg', content: { mediaType: 'image/jpeg' } });
  expect(unknown).toMatchObject({ name: 'IMG_3.jpg', content: { mediaType: 'image/jpeg' } });
});

test('HEIC that cannot be read here says what to do', async () => {
  const picked = { name: 'IMG_2.HEIC', content: content('image/heic', 9_000) };
  await expect(prepare(picked)).rejects.toThrow(/Save it as JPEG or PNG/);
  await expect(prepare(picked)).rejects.toThrow(NotAttachedError);
});

test('a large screenshot stays sharp unless that makes it too heavy', async () => {
  const size = { width: 5_120, height: 2_880 };
  const sharp = content('image/png', 3_000_000, size);
  expect(await prepare({ name: 's.png', content: sharp })).toMatchObject({ name: 's.png' });
  expect(saved).toEqual(['png']);
  const heavy = content('image/png', 30_000_000, size, { png: largestPicture + 1 });
  expect(await prepare({ name: 's.png', content: heavy })).toMatchObject({ name: 's.jpg' });
  expect(saved).toEqual(['png', 'png', 'jpeg']);
});

test('a file and an SVG go as they are, up to 50 MB', async () => {
  for (const type of ['image/svg+xml', 'text/html', undefined]) {
    const picked = { name: 'page', content: content(type, 1_000) };
    expect(await prepare(picked)).toBe(picked);
  }
  const large = { name: 'a.zip', content: content('application/zip', largestFile + 1) };
  await expect(prepare(large)).rejects.toThrow('A file can have up to 50 MB.');
});

test('what only calls itself a picture is left to the hub, which looks at the bytes', async () => {
  const picked = { name: 'a.png', content: content('image/png', 1_000) };
  expect(await prepare(picked)).toBe(picked);
});

test('a photo that cannot be written anew does not go, because it may know its place', async () => {
  for (const type of ['image/jpeg', 'image/webp']) {
    const picked = { name: 'IMG_4', content: content(type, 1_000) };
    await expect(prepare(picked)).rejects.toThrow(NotAttachedError);
  }
  const size = { width: 80, height: 60 };
  await prepare({ name: 'IMG_5.webp', content: content('image/webp', 1_000, size) });
  expect(saved).toEqual(['png']);
});
