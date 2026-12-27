use std::{path::PathBuf, sync::OnceLock};

use objc2::{
    MainThreadMarker, MainThreadOnly, define_class, extern_class, extern_methods, rc::Retained,
    runtime::NSObject,
};
use objc2_app_kit::{NSApplication, NSPasteboard, NSResponder, NSUpdateDynamicServices};
use objc2_foundation::{NSString, NSURL};
use tauri::AppHandle;

use crate::to_send;

const FILE_ADDRESS: &str = "public.file-url";

static APP: OnceLock<AppHandle> = OnceLock::new();

define_class!(
    #[unsafe(super(NSObject))]
    #[thread_kind = MainThreadOnly]
    struct Receiver;

    impl Receiver {
        #[unsafe(method(sendFiles:userData:error:))]
        fn send_files(&self, chosen: &NSPasteboard, _: Option<&NSString>, _: *mut *mut NSString) {
            if let Some(app) = APP.get() {
                to_send::offer(app, paths_on(chosen));
            }
        }
    }
);

impl Receiver {
    extern_methods!(
        #[unsafe(method(new))]
        fn new(main_thread: MainThreadMarker) -> Retained<Self>;
    );
}

extern_class!(
    #[unsafe(super(NSResponder))]
    #[thread_kind = MainThreadOnly]
    #[name = "NSApplication"]
    struct AppWithServices;
);

impl AppWithServices {
    extern_methods!(
        #[unsafe(method(setServicesProvider:))]
        fn set_services_provider(&self, receiver: Option<&Receiver>);
    );
}

pub fn listen(app: &AppHandle) {
    let ready = MainThreadMarker::new().and_then(|main_thread| {
        NSApplication::sharedApplication(main_thread)
            .downcast::<AppWithServices>()
            .ok()
            .zip(Some(Receiver::new(main_thread)))
    });
    let Some((running, receiver)) = ready.filter(|_| APP.set(app.clone()).is_ok()) else {
        log::error!("the entry in the menu of the Finder has no effect");
        return;
    };
    running.set_services_provider(Some(&receiver));
    NSUpdateDynamicServices();
}

fn paths_on(chosen: &NSPasteboard) -> Vec<PathBuf> {
    let kind = NSString::from_str(FILE_ADDRESS);
    let files = chosen.pasteboardItems().map(|files| files.to_vec());
    let path = |address: &NSString| NSURL::URLWithString(address)?.filePathURL()?.path();
    files
        .into_iter()
        .flatten()
        .filter_map(|file| path(&*file.stringForType(&kind)?))
        .map(|path| PathBuf::from(path.to_string()))
        .collect()
}
