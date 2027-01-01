use std::sync::{Arc, OnceLock};

use windows::{
    Devices::Enumeration::{DeviceClass, DeviceInformation, DeviceWatcher},
    Foundation::TypedEventHandler,
    core::Result,
};
use windows_registry::{CURRENT_USER, LOCAL_MACHINE};

use super::{
    line::Signals,
    talk::{Camera, End, List},
};
use crate::words::Reason;

const SWITCHES: &str =
    r"Software\Microsoft\Windows\CurrentVersion\CapabilityAccessManager\ConsentStore\webcam";
const OF_DESKTOP_APPS: &str = "NonPackaged";
const SWITCH: &str = "Value";
const OFF: &str = "Deny";

static WATCHER: OnceLock<Result<DeviceWatcher>> = OnceLock::new();

pub fn listen(signals: &Arc<Signals>) {
    if let Err(error) = WATCHER.get_or_init(|| watch(signals)) {
        log::warn!("nobody tells when a camera is plugged in: {error}");
    }
}

fn watch(signals: &Arc<Signals>) -> Result<DeviceWatcher> {
    let watcher = DeviceInformation::CreateWatcherDeviceClass(DeviceClass::VideoCapture)?;
    let told = Arc::clone(signals);
    watcher.Added(&TypedEventHandler::new(move |_, _| {
        told.changed.notify_one();
        Ok(())
    }))?;
    let told = Arc::clone(signals);
    watcher.Updated(&TypedEventHandler::new(move |_, _| {
        told.changed.notify_one();
        Ok(())
    }))?;
    let told = Arc::clone(signals);
    watcher.Removed(&TypedEventHandler::new(move |_, _| {
        told.changed.notify_one();
        Ok(())
    }))?;
    watcher.Start()?;
    Ok(watcher)
}

pub fn list() -> List {
    let cameras = found().unwrap_or_else(|error| {
        log::warn!("Windows does not name its cameras: {error}");
        Vec::new()
    });
    List {
        cameras,
        lacks: refusal().map(|_| End::NotAllowed),
    }
}

fn found() -> Result<Vec<Camera>> {
    let found = DeviceInformation::FindAllAsyncDeviceClass(DeviceClass::VideoCapture)?.join()?;
    found
        .into_iter()
        .map(|camera| {
            Ok(Camera {
                id: camera.Id()?.to_string(),
                name: camera.Name()?.to_string(),
                is_phone: false,
            })
        })
        .collect()
}

pub fn refusal() -> Option<Reason> {
    let of_desktop_apps = format!(r"{SWITCHES}\{OF_DESKTOP_APPS}");
    let is_off = [SWITCHES, of_desktop_apps.as_str()].iter().any(|switch| {
        [CURRENT_USER, LOCAL_MACHINE].iter().any(|part| {
            part.open(switch)
                .and_then(|switch| switch.get_string(SWITCH))
                .is_ok_and(|value| value == OFF)
        })
    });
    is_off.then_some(Reason::WindowsKeepsTheCamera)
}

pub async fn ask() {}
