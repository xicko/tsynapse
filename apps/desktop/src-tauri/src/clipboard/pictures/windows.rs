use std::{io::Cursor, num::NonZero};

use clipboard_rs::{Clipboard as _, ClipboardContext};
use clipboard_win::{Clipboard, SysResult, options::NoClear, raw};
use image::{DynamicImage, ImageFormat, ImageResult, Rgba, RgbaImage, imageops};

use super::{super::marks, MOST_PIXELS, is_png};

const PNG: &str = "PNG";
const ATTEMPTS: usize = 10;
const BYTES_OF_A_PIXEL: usize = 4;

pub fn read(context: &ClipboardContext) -> Option<Vec<u8>> {
    if let Ok(png) = context.get_buffer(PNG) {
        return Some(png);
    }
    let bitmap = read_bitmap().ok()?;
    if bitmap.len() > MOST_PIXELS * BYTES_OF_A_PIXEL {
        return None;
    }
    encode(&image::load_from_memory(&bitmap).ok()?, ImageFormat::Png).ok()
}

fn read_bitmap() -> SysResult<Vec<u8>> {
    let _open = Clipboard::new_attempts(ATTEMPTS)?;
    let mut bitmap = Vec::new();
    raw::get_bitmap(&mut bitmap)?;
    Ok(bitmap)
}

pub fn put(_: &ClipboardContext, picture: &[u8]) -> Result<(), String> {
    let bitmap = as_bitmap(picture).map_err(|error| error.to_string())?;
    let mut formats = marks::of_a_clip(false);
    if is_png(picture) {
        formats.push((PNG, picture.to_vec()));
    }
    write(&formats, &bitmap).map_err(|error| error.to_string())
}

fn write(formats: &[(&str, Vec<u8>)], bitmap: &[u8]) -> SysResult<()> {
    let _open = Clipboard::new_attempts(ATTEMPTS)?;
    raw::empty()?;
    for (name, bytes) in formats {
        let format = raw::register_format(name).map_or(0, NonZero::get);
        raw::set_without_clear(format, bytes)?;
    }
    raw::set_bitmap_with(bitmap, NoClear)
}

fn as_bitmap(picture: &[u8]) -> ImageResult<Vec<u8>> {
    let picture = image::load_from_memory(picture)?.into_rgba8();
    let mut on_white = RgbaImage::from_pixel(picture.width(), picture.height(), Rgba([255; 4]));
    imageops::overlay(&mut on_white, &picture, 0, 0);
    let without_alpha = DynamicImage::from(DynamicImage::from(on_white).into_rgb8());
    encode(&without_alpha, ImageFormat::Bmp)
}

fn encode(picture: &DynamicImage, format: ImageFormat) -> ImageResult<Vec<u8>> {
    let mut encoded = Cursor::new(Vec::new());
    picture.write_to(&mut encoded, format)?;
    Ok(encoded.into_inner())
}
