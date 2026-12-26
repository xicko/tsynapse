use std::net::IpAddr;

use objc2_app_kit::NSWorkspace;
use objc2_foundation::{NSString, NSURL};
use tauri::AppHandle;

use super::{System, follow, host};
use crate::error::Result;

pub fn opens(system: System) -> bool {
    let link = NSString::from_str(match system {
        System::Windows => "rdp://",
        System::MacOs => "vnc://",
    });
    NSURL::URLWithString(&link).is_some_and(|link| {
        NSWorkspace::sharedWorkspace()
            .URLForApplicationToOpenURL(&link)
            .is_some()
    })
}

pub fn open(app: &AppHandle, system: System, address: IpAddr) -> Result<()> {
    follow(app, link(system, address))
}

fn link(system: System, address: IpAddr) -> String {
    let host = host(address);
    match system {
        System::Windows => {
            let host = host.replace('[', "%5B").replace(']', "%5D");
            format!("rdp://full%20address=s:{host}:3389")
        }
        System::MacOs => format!("vnc://{host}"),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_links_are_those_that_the_apps_of_a_mac_read() {
        let [v4, v6] = ["100.64.0.2", "fd7a:115c:a1e0::2"].map(|text| text.parse().unwrap());
        for (system, address, expected) in [
            (
                System::Windows,
                v4,
                "rdp://full%20address=s:100.64.0.2:3389",
            ),
            (
                System::Windows,
                v6,
                "rdp://full%20address=s:%5Bfd7a:115c:a1e0::2%5D:3389",
            ),
            (System::MacOs, v4, "vnc://100.64.0.2"),
            (System::MacOs, v6, "vnc://[fd7a:115c:a1e0::2]"),
        ] {
            assert_eq!(link(system, address), expected);
        }
    }

    #[test]
    fn a_mac_always_opens_the_screen_of_another_mac() {
        assert!(opens(System::MacOs));
    }
}
