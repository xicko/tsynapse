import { Buffer } from 'node:buffer';

const quality = 0.86;
const edge = 'rgba(127, 127, 140, 0.45)';

function draw({ source, width, radius, quality: wanted, edge: colour }) {
  const image = new Image();
  image.src = source;
  return image.decode().then(() => {
    const height = Math.round((image.height * width) / image.width);
    const canvas = Object.assign(document.createElement('canvas'), { width, height });
    const context = canvas.getContext('2d');
    context.imageSmoothingQuality = 'high';
    context.beginPath();
    context.roundRect(1, 1, width - 2, height - 2, radius);
    context.save();
    context.clip();
    context.drawImage(image, 0, 0, width, height);
    context.restore();
    context.lineWidth = 2;
    context.strokeStyle = colour;
    context.stroke();
    return canvas.toDataURL('image/webp', wanted);
  });
}

export async function finish(browser, picture, { width, radius }) {
  const page = await browser.newPage();
  const source = `data:image/png;base64,${picture.toString('base64')}`;
  const drawn = await page.evaluate(draw, { source, width, radius, quality, edge });
  await page.close();
  return Buffer.from(drawn.slice(drawn.indexOf(',') + 1), 'base64');
}
