use std::{env, sync::Arc, thread, time::Duration};

use clipboard_rs::{
    Clipboard as _, ClipboardContent, ClipboardContext, ClipboardHandler, ClipboardWatcher as _,
    ClipboardWatcherContext, WatcherShutdown,
};

use super::{Board, Item, Watching, marks, pictures};

const LOOK_AGAIN: Duration = Duration::from_millis(500);
const WAYLAND: &str = "This desktop uses Wayland, so what you copy here is not shared by itself. Send it from the page Copied, or with tsyn copy in a terminal.";
const NO_CLIPBOARD: &str = "This computer has no clipboard that an app can use.";
#[cfg(target_os = "macos")]
const MAC_REFUSES: &str = "macOS does not let tsynapse read the clipboard. Allow it in System Settings, Privacy & Security, Paste from Other Apps.";

pub struct System(ClipboardContext);

struct Handler<Told>(Told);

impl<Told: FnMut()> ClipboardHandler for Handler<Told> {
    fn on_clipboard_change(&mut self) {
        (self.0)();
    }
}

struct Watcher {
    _ends_with_it: WatcherShutdown,
}

impl Watching for Watcher {}

pub fn is_closed_to_apps() -> bool {
    env::var_os("WAYLAND_DISPLAY").is_some_and(|name| !name.is_empty())
}

pub fn open() -> Result<Arc<dyn Board>, &'static str> {
    if is_closed_to_apps() {
        return Err(WAYLAND);
    }
    match ClipboardContext::new() {
        Ok(context) => Ok(Arc::new(System(context))),
        Err(error) => {
            log::warn!("the clipboard does not open: {error}");
            Err(NO_CLIPBOARD)
        }
    }
}

impl Board for System {
    fn refusal(&self) -> Option<&'static str> {
        refusal()
    }

    fn formats(&self) -> Vec<String> {
        self.0.available_formats().unwrap_or_default()
    }

    fn content(&self, format: &str) -> Option<Vec<u8>> {
        self.0.get_buffer(format).ok()
    }

    fn text(&self) -> Option<String> {
        let text = self.0.get_text().ok()?;
        Some(if cfg!(windows) {
            text.replace("\r\n", "\n")
        } else {
            text
        })
    }

    fn picture(&self) -> Option<Vec<u8>> {
        pictures::read(&self.0)
    }

    fn put(&self, item: &Item, is_sensitive: bool) -> Result<(), String> {
        let text = match item {
            Item::Text(text) => text,
            Item::Picture(picture) => return pictures::put(&self.0, picture),
        };
        let text = if cfg!(windows) {
            text.replace("\r\n", "\n").replace('\n', "\r\n")
        } else {
            text.to_owned()
        };
        let mut contents = Vec::new();
        if cfg!(not(any(windows, target_os = "macos"))) {
            let for_toolkits = text.clone().into_bytes();
            contents.push(ClipboardContent::Other(
                "text/plain;charset=utf-8".into(),
                for_toolkits,
            ));
        }
        contents.push(ClipboardContent::Text(text));
        for (format, bytes) in marks::of_a_clip(is_sensitive) {
            contents.push(ClipboardContent::Other(format.into(), bytes));
        }
        self.0.set(contents).map_err(|error| error.to_string())
    }

    fn clear(&self) -> Result<(), String> {
        self.0.clear().map_err(|error| error.to_string())
    }

    fn watch(&self, told: Box<dyn FnMut() + Send>) -> Result<Box<dyn Watching>, String> {
        let mut watcher = ClipboardWatcherContext::new_with_interval(LOOK_AGAIN)
            .map_err(|error| error.to_string())?;
        watcher.add_handler(Handler(told));
        let ends_with_it = watcher.get_shutdown_channel();
        thread::Builder::new()
            .name("clipboard".into())
            .spawn(move || watcher.start_watch())
            .map_err(|error| error.to_string())?;
        Ok(Box::new(Watcher {
            _ends_with_it: ends_with_it,
        }))
    }
}

#[cfg(target_os = "macos")]
fn refusal() -> Option<&'static str> {
    use objc2::available;
    use objc2_app_kit::{NSPasteboard, NSPasteboardAccessBehavior};

    if !available!(macos = 15.4) {
        return None;
    }
    let behavior = NSPasteboard::generalPasteboard().accessBehavior();
    [
        NSPasteboardAccessBehavior::Ask,
        NSPasteboardAccessBehavior::AlwaysDeny,
    ]
    .contains(&behavior)
    .then_some(MAC_REFUSES)
}

#[cfg(not(target_os = "macos"))]
fn refusal() -> Option<&'static str> {
    None
}
