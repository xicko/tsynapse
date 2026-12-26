use std::net::IpAddr;

use gio::AppInfo;
use tauri::AppHandle;

use super::{System, follow, host};
use crate::error::Result;

fn scheme(system: System) -> &'static str {
    match system {
        System::Windows => "rdp",
        System::MacOs => "vnc",
    }
}

pub fn opens(system: System) -> bool {
    AppInfo::default_for_uri_scheme(scheme(system)).is_some()
}

pub fn open(app: &AppHandle, system: System, address: IpAddr) -> Result<()> {
    follow(app, format!("{}://{}", scheme(system), host(address)))
}
