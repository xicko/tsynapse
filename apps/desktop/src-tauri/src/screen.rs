#[cfg_attr(target_os = "macos", path = "screen/mac.rs")]
#[cfg_attr(windows, path = "screen/windows.rs")]
#[cfg_attr(target_os = "linux", path = "screen/linux.rs")]
mod here;

use std::net::IpAddr;

use serde::{Deserialize, Serialize};
use tauri::AppHandle;
use tauri_plugin_opener::OpenerExt;

use crate::{
    address::is_in_tailnet,
    error::{Error, Result},
};

#[derive(Clone, Copy, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum System {
    Windows,
    MacOs,
}

pub fn openable() -> Vec<System> {
    [System::Windows, System::MacOs]
        .into_iter()
        .filter(|system| here::opens(*system))
        .collect()
}

pub fn open(app: &AppHandle, system: System, address: IpAddr) -> Result<()> {
    let address = checked(address)?;
    if !here::opens(system) {
        return Err(Error::NoScreenProgram);
    }
    here::open(app, system, address)
}

fn checked(address: IpAddr) -> Result<IpAddr> {
    if is_in_tailnet(address) {
        Ok(address.to_canonical())
    } else {
        Err(Error::OutsideTailnet)
    }
}

fn follow(app: &AppHandle, link: String) -> Result<()> {
    Ok(app.opener().open_url(link, None::<&str>)?)
}

fn host(address: IpAddr) -> String {
    match address {
        IpAddr::V4(address) => address.to_string(),
        IpAddr::V6(address) => format!("[{address}]"),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_an_address_of_the_tailnet_is_opened() {
        for (address, expected) in [
            ("100.64.0.2", Some("100.64.0.2")),
            ("fd7a:115c:a1e0::2", Some("[fd7a:115c:a1e0::2]")),
            ("::ffff:100.64.0.2", Some("100.64.0.2")),
            ("127.0.0.1", None),
            ("192.168.1.2", None),
            ("203.0.113.7", None),
            ("::1", None),
            ("fd7a:115c:a1e1::2", None),
        ] {
            let checked = checked(address.parse().unwrap()).ok().map(host);
            assert_eq!(checked.as_deref(), expected, "{address}");
        }
    }

    #[test]
    fn the_page_cannot_name_anything_but_a_system_and_an_address() {
        assert_eq!(
            serde_json::from_str::<System>("\"macos\"").unwrap(),
            System::MacOs
        );
        for text in ["linux", "vnc://100.64.0.2", "/v:100.64.0.2", ""] {
            let quoted = serde_json::to_string(text).unwrap();
            assert!(serde_json::from_str::<System>(&quoted).is_err(), "{text}");
            assert!(serde_json::from_str::<IpAddr>(&quoted).is_err(), "{text}");
        }
    }
}
