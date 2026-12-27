#[cfg(target_os = "macos")]
mod mac;
#[cfg(windows)]
mod windows;
#[cfg(not(any(windows, target_os = "macos")))]
mod x11;

#[cfg(target_os = "macos")]
pub use mac::{put, read};
#[cfg(windows)]
pub use windows::{put, read};
#[cfg(not(any(windows, target_os = "macos")))]
pub use x11::{put, read};

#[cfg(any(windows, target_os = "macos"))]
const MOST_PIXELS: usize = 40_000_000;

fn is_png(picture: &[u8]) -> bool {
    picture.starts_with(b"\x89PNG")
}

#[cfg(not(windows))]
fn with_marks(offers: Vec<(&'static str, Vec<u8>)>) -> Vec<clipboard_rs::ClipboardContent> {
    offers
        .into_iter()
        .chain(super::marks::of_a_clip(false))
        .map(|(format, bytes)| clipboard_rs::ClipboardContent::Other(format.into(), bytes))
        .collect()
}
