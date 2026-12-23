const longestSide = 320;
const quality = 0.8;
const patience = 4_000;
const drawnByTheHub = /^image\/(gif|jpeg|png|webp)$/;

const heard = (element: HTMLElement, name: string) =>
  new Promise<void>((resolve, reject) => {
    element.addEventListener(name, () => resolve(), { once: true });
    element.addEventListener('error', () => reject(new Error('It cannot be drawn.')), {
      once: true,
    });
  });

function drawn(what: CanvasImageSource, width: number, height: number) {
  const scale = Math.min(longestSide / Math.max(width, height), 1);
  const canvas = document.createElement('canvas');
  canvas.width = Math.max(Math.round(width * scale), 1);
  canvas.height = Math.max(Math.round(height * scale), 1);
  const context = canvas.getContext('2d');
  if (!context) return Promise.resolve(null);
  context.fillStyle = 'white';
  context.fillRect(0, 0, canvas.width, canvas.height);
  context.drawImage(what, 0, 0, canvas.width, canvas.height);
  return new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', quality));
}

async function ofPicture(address: string) {
  const picture = new Image();
  picture.src = address;
  await picture.decode();
  return drawn(picture, picture.naturalWidth, picture.naturalHeight);
}

async function ofVideo(address: string) {
  const video = document.createElement('video');
  video.muted = true;
  video.playsInline = true;
  video.preload = 'auto';
  try {
    const ready = heard(video, 'loadeddata');
    video.src = address;
    await ready;
    const there = heard(video, 'seeked');
    video.currentTime = Math.min(video.duration / 10, 10) || 0;
    await there;
    return await drawn(video, video.videoWidth, video.videoHeight);
  } finally {
    video.removeAttribute('src');
    video.load();
  }
}

export async function thumbnailOf(file: File): Promise<Blob | undefined> {
  const isVideo = file.type.startsWith('video/');
  if (!isVideo && (!file.type.startsWith('image/') || drawnByTheHub.test(file.type))) {
    return undefined;
  }
  let end: ReturnType<typeof setTimeout> | undefined;
  let address: string | undefined;
  try {
    address = URL.createObjectURL(file);
    const tooLate = new Promise<null>((resolve) => {
      end = setTimeout(() => resolve(null), patience);
    });
    const picture = await Promise.race([isVideo ? ofVideo(address) : ofPicture(address), tooLate]);
    return picture ?? undefined;
  } catch {
    return undefined;
  } finally {
    clearTimeout(end);
    if (address) URL.revokeObjectURL(address);
  }
}
