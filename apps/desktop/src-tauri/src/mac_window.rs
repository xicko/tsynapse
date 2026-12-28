use std::sync::mpsc;

use objc2::{MainThreadMarker, rc::Retained};
use objc2_app_kit::{NSApplication, NSWindow};
use objc2_foundation::NSString;
use tauri::WebviewWindow;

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
    let (sender, answer) = mpsc::channel();
    let asked = window.run_on_main_thread(move || {
        let thread = MainThreadMarker::new();
        let app = thread.map(NSApplication::sharedApplication);
        let _ = sender.send(app.is_some_and(|app| app.isHidden()));
    });
    asked.is_ok() && answer.recv().unwrap_or_default()
}
