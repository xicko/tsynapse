use std::{sync::mpsc::channel, time::Duration};

use clipboard_rs::{Clipboard as _, ClipboardContext, RustImageData, common::RustImage as _};
use gtk::{Clipboard, gdk, glib::MainContext};

use super::{super::LARGEST_PICTURE, is_png, with_marks};

const PNG: &str = "image/png";
const JPEG: &str = "image/jpeg";
const PATIENCE: Duration = Duration::from_secs(10);

pub fn read(_: &ClipboardContext) -> Option<Vec<u8>> {
    let (sender, content) = channel();
    MainContext::default().invoke(move || {
        let clipboard = Clipboard::get(&gdk::SELECTION_CLIPBOARD);
        clipboard.request_contents(&gdk::Atom::intern(PNG), move |_, read| {
            let _ = sender.send(read.data());
        });
    });
    let png = content.recv_timeout(PATIENCE).ok()?;
    (!png.is_empty()).then_some(png)
}

pub fn put(context: &ClipboardContext, picture: &[u8]) -> Result<(), String> {
    let offers = if is_png(picture) {
        vec![(PNG, picture.to_vec())]
    } else {
        as_jpeg_and_png(picture)?
    };
    context
        .set(with_marks(offers))
        .map_err(|error| error.to_string())
}

fn as_jpeg_and_png(jpeg: &[u8]) -> Result<Vec<(&'static str, Vec<u8>)>, String> {
    let png = RustImageData::from_bytes(jpeg)
        .and_then(|picture| picture.to_png())
        .map_err(|error| error.to_string())?;
    let mut offers = vec![(JPEG, jpeg.to_vec())];
    if png.get_bytes().len() <= LARGEST_PICTURE {
        offers.push((PNG, png.get_bytes().to_vec()));
    }
    Ok(offers)
}
