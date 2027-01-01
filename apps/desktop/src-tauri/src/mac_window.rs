use std::sync::mpsc;

use objc2::{MainThreadMarker, rc::Retained};
use objc2_app_kit::{NSApplication, NSWindow};
use objc2_foundation::NSString;
use tauri::{Manager, WebviewWindow};
use tauri_nspanel::ManagerExt;
use tokio::sync::oneshot;

use crate::error;

pub fn of_the_system(window: &WebviewWindow) -> Option<Retained<NSWindow>> {
    let address = window.ns_window().ok()?.cast_const();
    let all = NSApplication::sharedApplication(MainThreadMarker::new()?).windows();
    all.iter()
        .find(|one| Retained::as_ptr(one).cast() == address)
}

pub fn keep_its_place(window: &WebviewWindow) -> tauri::Result<()> {
    let window = window.clone();
    window.clone().run_on_main_thread(move || {
        let name = NSString::from_str(window.label());
        let is_kept = of_the_system(&window).is_some_and(|window| {
            window.setFrameUsingName(&name);
            window.setFrameAutosaveName(&name)
        });
        if !is_kept {
            log::warn!("nobody keeps the place of the window");
        }
    })
}

pub fn is_app_hidden(window: &WebviewWindow) -> bool {
    is_so(window, |_| {
        let thread = MainThreadMarker::new();
        let app = thread.map(NSApplication::sharedApplication);
        app.is_some_and(|app| app.isHidden())
    })
}

pub fn is_on_a_screen(window: &WebviewWindow) -> bool {
    is_so(window, |window| {
        of_the_system(window).is_some_and(|window| window.screen().is_some())
    })
}

fn is_so(
    window: &WebviewWindow,
    look: impl FnOnce(&WebviewWindow) -> bool + Send + 'static,
) -> bool {
    let (sender, answer) = mpsc::channel();
    let owned = window.clone();
    let asked = window.run_on_main_thread(move || {
        let _ = sender.send(look(&owned));
    });
    asked.is_ok() && answer.recv().unwrap_or_default()
}

pub async fn let_go(window: &WebviewWindow) -> error::Result<()> {
    on_the_main_thread(window, |window| {
        if let Ok(panel) = window.app_handle().get_webview_panel(window.label()) {
            panel.to_window();
        }
        Ok(())
    })
    .await
}

pub async fn on_the_main_thread(
    window: &WebviewWindow,
    work: impl FnOnce(&WebviewWindow) -> tauri::Result<()> + Send + 'static,
) -> error::Result<()> {
    let (sender, done) = oneshot::channel();
    let owned = window.clone();
    window.run_on_main_thread(move || {
        let _ = sender.send(work(&owned));
    })?;
    match done.await {
        Ok(result) => Ok(result?),
        Err(_) => Err(tauri::Error::FailedToReceiveMessage.into()),
    }
}
