use std::{
    cell::Cell,
    time::{Duration, Instant},
};

use tauri::WebviewWindow;
use webkit2gtk::WebViewExt;

const TOO_SOON: Duration = Duration::from_secs(10);

pub fn load_again(window: &WebviewWindow) -> tauri::Result<()> {
    window.with_webview(|page| {
        let loaded = Cell::new(Instant::now());
        page.inner()
            .connect_web_process_terminated(move |page, reason| {
                if loaded.replace(Instant::now()).elapsed() < TOO_SOON {
                    log::error!("the page ended again at once and stays empty: {reason:?}");
                    return;
                }
                log::warn!("the page ended, it is loaded again: {reason:?}");
                page.reload();
            });
    })
}
