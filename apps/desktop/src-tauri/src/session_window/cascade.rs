use objc2::{MainThreadMarker, rc::Retained};
use objc2_app_kit::{NSApplication, NSWindow};
use objc2_foundation::{NSPoint, NSRect};
use tauri::{Manager, WebviewWindow};

use super::is_one;
use crate::window;

pub fn step_aside(window: &WebviewWindow) -> tauri::Result<()> {
    let window = window.clone();
    window.clone().run_on_main_thread(move || {
        let others: Vec<_> = window::all(window.app_handle())
            .filter(|other| is_one(other.label()) && other.label() != window.label())
            .filter(|other| other.is_visible().unwrap_or_default())
            .filter_map(|other| of_the_system(&other))
            .collect();
        if let Some(window) = of_the_system(&window) {
            uncover(&window, &others);
        }
    })
}

fn uncover(window: &NSWindow, others: &[Retained<NSWindow>]) {
    for _ in others {
        let place = top_left(window.frame());
        let Some(covered) = others.iter().find(|other| top_left(other.frame()) == place) else {
            return;
        };
        let next = covered.cascadeTopLeftFromPoint(NSPoint::ZERO);
        window.cascadeTopLeftFromPoint(next);
    }
}

fn of_the_system(window: &WebviewWindow) -> Option<Retained<NSWindow>> {
    let address = window.ns_window().ok()?.cast_const();
    let all = NSApplication::sharedApplication(MainThreadMarker::new()?).windows();
    all.iter()
        .find(|one| Retained::as_ptr(one).cast() == address)
}

fn top_left(NSRect { origin, size }: NSRect) -> NSPoint {
    NSPoint::new(origin.x, origin.y + size.height)
}
