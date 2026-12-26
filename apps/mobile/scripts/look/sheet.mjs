const height = 800;
const width = 2_000;

const drawing = ({ name, picture }) =>
  `<figure><img src="data:image/png;base64,${picture.toString('base64')}"><figcaption>${name}</figcaption></figure>`;

const style = `
  body { margin: 0; padding: 24px; display: flex; flex-wrap: wrap; gap: 24px; background: #808080; }
  figure { margin: 0; }
  img { height: ${height}px; display: block; }
  figcaption { font: 20px sans-serif; color: white; padding-top: 8px; }
`;

export async function drawSheet(browser, pictures) {
  const page = await browser.newPage({ viewport: { width, height } });
  await page.setContent(`<style>${style}</style>${pictures.map(drawing).join('')}`);
  const sheet = await page.screenshot({ fullPage: true, type: 'png' });
  await page.close();
  return sheet;
}
