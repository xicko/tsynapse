use std::{
    cell::Cell,
    time::{Duration, Instant},
};

use tauri::{AppHandle, Manager, WebviewWindow};
use webkit2gtk::{WebProcessTerminationReason, WebViewExt};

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

pub fn end(app: &AppHandle, label: &str) {
    if let Some(window) = app.get_webview_window(label) {
        end_process_of(&window);
    }
}

pub fn end_every_one(app: &AppHandle) {
    app.webview_windows().values().for_each(end_process_of);
}

fn end_process_of(window: &WebviewWindow) {
    if let Err(error) = window.with_webview(|page| page.inner().terminate_web_process()) {
        log::error!("the process of the page could not be ended: {error}");
    }
}
