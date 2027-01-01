use std::{cell::OnceCell, sync::OnceLock};

use objc2::{
    MainThreadMarker, MainThreadOnly, define_class, extern_class, extern_methods,
    rc::Retained,
    runtime::{NSObject, NSObjectProtocol},
    sel,
};
use objc2_app_kit::{NSResponder, NSView, NSWindowOcclusionState};
use objc2_foundation::NSNotification;
use tauri::{AppHandle, WebviewWindow};

use crate::{heard::hear, mac_window::of_the_system};

const CHANGED: &str = "NSWindowDidChangeOcclusionStateNotification";

static APP: OnceLock<AppHandle> = OnceLock::new();

thread_local! {
    static WATCHER: OnceCell<Retained<Watcher>> = const { OnceCell::new() };
}

define_class!(
    #[unsafe(super(NSObject))]
    #[thread_kind = MainThreadOnly]
    struct Watcher;

    impl Watcher {
        #[unsafe(method(sightChanged:))]
        fn sight_changed(&self, _: &NSNotification) {
            if let Some(app) = APP.get() {
                super::look(app);
            }
        }
    }
);

impl Watcher {
    extern_methods!(
        #[unsafe(method(new))]
        fn new(main_thread: MainThreadMarker) -> Retained<Self>;
    );
}

extern_class!(
    #[unsafe(super(NSView, NSResponder, NSObject))]
    #[thread_kind = MainThreadOnly]
    #[name = "WKWebView"]
    struct PageView;
);

impl PageView {
    extern_methods!(
        #[unsafe(method(_killWebContentProcessAndResetState))]
        fn end_process(&self);
    );
}

pub fn listen(app: &AppHandle) {
    let watcher = MainThreadMarker::new().map(Watcher::new);
    let Some(watcher) = watcher.filter(|_| APP.set(app.clone()).is_ok()) else {
        log::error!("the page of a covered window stays open");
        return;
    };
    hear(&watcher, sel!(sightChanged:), &[CHANGED]);
    WATCHER.with(|kept| kept.set(watcher).is_ok());
}

pub fn is_seen(window: &WebviewWindow) -> Option<bool> {
    let state = of_the_system(window)?.occlusionState();
    Some(state.contains(NSWindowOcclusionState::Visible))
}

pub fn end_process_of(window: &WebviewWindow) -> bool {
    let content = of_the_system(window).and_then(|window| window.contentView());
    let Some(page) = content.and_then(page_in) else {
        return false;
    };
    let can_end = page.respondsToSelector(sel!(_killWebContentProcessAndResetState));
    if can_end {
        page.end_process();
    }
    can_end
}

fn page_in(view: Retained<NSView>) -> Option<Retained<PageView>> {
    match view.downcast::<PageView>() {
        Ok(page) => Some(page),
        Err(view) => view.subviews().iter().find_map(page_in),
    }
}
