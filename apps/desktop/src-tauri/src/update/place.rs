use std::{
    env::consts::{ARCH, OS},
    net::{IpAddr, Ipv4Addr, Ipv6Addr},
};

use tauri::utils::{config::BundleType, platform::bundle_type};
use tokio::net::lookup_host;
use url::{Host, Url};

use crate::error::{Error, Result};

const SHARED: [u8; 2] = [100, 64];
const TAILNET: [u16; 3] = [0xfd7a, 0x115c, 0xa1e0];

pub fn kind_of_package() -> Option<&'static str> {
    match bundle_type()? {
        BundleType::App | BundleType::Dmg => Some("app"),
        BundleType::AppImage => Some("appimage"),
        BundleType::Deb => Some("deb"),
        BundleType::Nsis => Some("nsis"),
        _ => None,
    }
}

pub fn question(hub: &str, package: &str) -> Result<Url> {
    let system = match OS {
        "macos" => "darwin",
        other => other,
    };
    let processor = match ARCH {
        "x86_64" => "amd64",
        "aarch64" => "arm64",
        other => other,
    };
    let path = format!("/api/v1/desktop-updates/{system}/{processor}/{package}");
    at_hub(hub, &path)
}

pub fn at_hub(hub: &str, path: &str) -> Result<Url> {
    let hub = Url::parse(hub).map_err(|_| Error::NoUpdates)?;
    hub.join(path).map_err(|_| Error::NoUpdates)
}

pub async fn is_safe(hub: &Url) -> bool {
    if hub.scheme() == "https" {
        return true;
    }
    match hub.host() {
        Some(Host::Ipv4(address)) => is_near(address.into()),
        Some(Host::Ipv6(address)) => is_near(address.into()),
        Some(Host::Domain(name)) => {
            let port = hub.port_or_known_default().unwrap_or(80);
            lookup_host((name, port)).await.is_ok_and(|found| {
                let addresses: Vec<_> = found.collect();
                !addresses.is_empty() && addresses.iter().all(|address| is_near(address.ip()))
            })
        }
        None => false,
    }
}

fn is_near(address: IpAddr) -> bool {
    match address.to_canonical() {
        IpAddr::V4(address) => address.is_loopback() || is_shared(address),
        IpAddr::V6(address) => address.is_loopback() || is_of_tailscale(address),
    }
}

fn is_shared(address: Ipv4Addr) -> bool {
    let [first, second, ..] = address.octets();
    first == SHARED[0] && second & 0xc0 == SHARED[1]
}

fn is_of_tailscale(address: Ipv6Addr) -> bool {
    address.segments().starts_with(&TAILNET)
}

#[cfg(test)]
mod tests {
    use tauri::async_runtime::block_on;

    use super::*;

    fn safe(address: &str) -> bool {
        block_on(is_safe(&Url::parse(address).unwrap()))
    }

    #[test]
    fn plain_http_is_only_for_the_tailnet_and_this_computer() {
        for near in [
            "http://127.0.0.1:7420",
            "http://localhost:7420",
            "http://[::1]:7420",
            "http://100.64.0.1:7420",
            "http://100.127.255.254",
            "http://[fd7a:115c:a1e0::1]:7420",
            "http://[::ffff:100.100.1.1]:7420",
            "https://example.com",
        ] {
            assert!(safe(near), "{near}");
        }
        for far in [
            "http://192.0.2.1:7420",
            "http://100.63.255.255",
            "http://100.128.0.1",
            "http://192.168.1.2:7420",
            "http://10.0.0.1",
            "http://[2001:db8::1]:7420",
            "http://[fd7a:115c:a1e1::1]",
            "http://nowhere.invalid:7420",
        ] {
            assert!(!safe(far), "{far}");
        }
    }

    #[test]
    fn the_question_names_the_system_as_the_hub_does() {
        let question = question("http://hub.test:7420", "app").unwrap();
        let path = question.path();
        assert!(path.starts_with("/api/v1/desktop-updates/"), "{path}");
        assert!(path.ends_with("/app"), "{path}");
        assert!(!path.contains("macos") && !path.contains("x86_64") && !path.contains("aarch64"));
    }

    #[test]
    fn a_file_always_comes_from_the_hub() {
        let hub = "http://hub.test:7420";
        let file = at_hub(hub, "/api/v1/programs/tsynapse-darwin-arm64.app.tar.gz").unwrap();
        assert_eq!(
            file.as_str(),
            "http://hub.test:7420/api/v1/programs/tsynapse-darwin-arm64.app.tar.gz"
        );
    }
}
