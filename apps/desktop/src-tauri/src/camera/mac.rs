use std::{
    mem,
    sync::{Arc, OnceLock},
};

use block2::{Block, RcBlock};
use objc2::{
    AnyThread, define_class, extern_class, extern_methods,
    rc::Retained,
    runtime::{Bool, NSObject, NSObjectProtocol},
    sel,
};
use objc2_foundation::{NSArray, NSNotification, NSString};
use tauri::async_runtime::channel;

use super::{
    line::Signals,
    talk::{Camera, End, List},
};
use crate::{heard::hear, words::Reason};

const PICTURES: &str = "vide";
const NOT_YET_ASKED: isize = 0;
const ALLOWED: isize = 3;
const PLUGGED_IN: &str = "AVCaptureDeviceWasConnectedNotification";
const UNPLUGGED: &str = "AVCaptureDeviceWasDisconnectedNotification";

static SIGNALS: OnceLock<Arc<Signals>> = OnceLock::new();

extern_class!(
    #[unsafe(super(NSObject))]
    #[name = "AVCaptureDevice"]
    struct Device;
);

impl Device {
    extern_methods!(
        #[unsafe(method(devicesWithMediaType:))]
        fn all(kind: &NSString) -> Retained<NSArray<Device>>;

        #[unsafe(method(uniqueID))]
        fn id(&self) -> Retained<NSString>;

        #[unsafe(method(localizedName))]
        fn name(&self) -> Retained<NSString>;

        #[unsafe(method(isContinuityCamera))]
        fn is_continuity_camera(&self) -> bool;

        #[unsafe(method(authorizationStatusForMediaType:))]
        fn permission(kind: &NSString) -> isize;

        #[unsafe(method(requestAccessForMediaType:completionHandler:))]
        fn request(kind: &NSString, then: &Block<dyn Fn(Bool)>);
    );
}

define_class!(
    #[unsafe(super(NSObject))]
    struct Watcher;

    impl Watcher {
        #[unsafe(method(camerasChanged:))]
        fn cameras_changed(&self, _: &NSNotification) {
            if let Some(signals) = SIGNALS.get() {
                signals.changed.notify_one();
            }
        }
    }
);

impl Watcher {
    extern_methods!(
        #[unsafe(method(init))]
        fn init(this: objc2::rc::Allocated<Self>) -> Retained<Self>;
    );
}

pub fn listen(signals: &Arc<Signals>) {
    if SIGNALS.set(Arc::clone(signals)).is_ok() {
        let watcher = Watcher::init(Watcher::alloc());
        hear(&watcher, sel!(camerasChanged:), &[PLUGGED_IN, UNPLUGGED]);
        mem::forget(watcher);
    }
}

pub fn list() -> List {
    let cameras = Device::all(&NSString::from_str(PICTURES));
    List {
        cameras: cameras.iter().map(|camera| describe(&camera)).collect(),
        lacks: refusal().map(|_| End::NotAllowed),
    }
}

pub fn refusal() -> Option<Reason> {
    (permission() != ALLOWED).then_some(Reason::MacKeepsTheCamera)
}

pub async fn ask() {
    if permission() != NOT_YET_ASKED {
        return;
    }
    let (sender, mut answers) = channel(1);
    {
        let then = RcBlock::new(move |_: Bool| {
            let _ = sender.try_send(());
        });
        Device::request(&NSString::from_str(PICTURES), &then);
    }
    answers.recv().await;
}

fn permission() -> isize {
    Device::permission(&NSString::from_str(PICTURES))
}

fn describe(camera: &Device) -> Camera {
    let knows_phones = camera.respondsToSelector(sel!(isContinuityCamera));
    Camera {
        id: camera.id().to_string(),
        name: camera.name().to_string(),
        is_phone: knows_phones && camera.is_continuity_camera(),
    }
}
