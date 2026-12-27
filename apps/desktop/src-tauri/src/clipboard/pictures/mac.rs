use clipboard_rs::{Clipboard as _, ClipboardContext, common::RustImage as _};

use super::{MOST_PIXELS, is_png, with_marks};

const PNG: &str = "public.png";
const JPEG: &str = "public.jpeg";

pub fn read(context: &ClipboardContext) -> Option<Vec<u8>> {
    if let Ok(png) = context.get_buffer(PNG) {
        return Some(png);
    }
    let picture = context.get_image().ok()?;
    let (width, height) = picture.get_size();
    if width as usize * height as usize > MOST_PIXELS {
        return None;
    }
    Some(picture.to_png().ok()?.get_bytes().to_vec())
}

pub fn put(context: &ClipboardContext, picture: &[u8]) -> Result<(), String> {
    let format = if is_png(picture) { PNG } else { JPEG };
    context
        .set(with_marks(vec![(format, picture.to_vec())]))
        .map_err(|error| error.to_string())
}
