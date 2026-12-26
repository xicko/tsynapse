use std::{
    cell::Cell,
    time::{Duration, Instant},
};

use tauri::{AppHandle, Manager, WebviewWindow};
use webkit2gtk::{WebProcessTerminationReason, WebViewExt};

use crate::window::LABEL;

const TOO_SOON: Duration = Duration::from_secs(10);

pub fn load_again(window: &WebviewWindow) -> tauri::Result<()> {
    window.with_webview(|page| {
        let loaded = Cell::new(Instant::now());
        page.inner()
            .connect_web_process_terminated(move |page, reason| {
                if reason == WebProcessTerminationReason::TerminatedByApi {
                    return;
                }
                if loaded.replace(Instant::now()).elapsed() < TOO_SOON {
                    log::error!("the page ended again at once and stays empty: {reason:?}");
                    return;
                }
                log::warn!("the page ended, it is loaded again: {reason:?}");
                page.reload();
            });
    })
}

pub fn end(app: &AppHandle) {
    let Some(window) = app.get_webview_window(LABEL) else {
        return;
    };
    if let Err(error) = window.with_webview(|page| page.inner().terminate_web_process()) {
        log::error!("the process of the page could not be ended: {error}");
    }
}
