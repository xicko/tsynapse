use std::{
    env,
    net::{IpAddr, SocketAddr},
    path::PathBuf,
    process::Command,
};

use tauri::AppHandle;
use windows_registry::CLASSES_ROOT;

use super::{System, follow, host};
use crate::error::{Error, Result};

const PORT: u16 = 3389;

fn remote_desktop() -> Option<PathBuf> {
    let windows = PathBuf::from(env::var_os("SystemRoot")?);
    let program = windows.join("System32").join("mstsc.exe");
    program.is_file().then_some(program)
}

pub fn opens(system: System) -> bool {
    match system {
        System::Windows => remote_desktop().is_some(),
        System::MacOs => CLASSES_ROOT
            .open("vnc")
            .is_ok_and(|scheme| scheme.get_string("URL Protocol").is_ok()),
    }
}

pub fn open(app: &AppHandle, system: System, address: IpAddr) -> Result<()> {
    if system == System::MacOs {
        return follow(app, format!("vnc://{}", host(address)));
    }
    let program = remote_desktop().ok_or(Error::NoScreenProgram)?;
    Command::new(program)
        .arg(computer(address))
        .spawn()
        .map_err(Error::RemoteDesktop)?;
    Ok(())
}

fn computer(address: IpAddr) -> String {
    format!("/v:{}", SocketAddr::new(address, PORT))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn remote_desktop_gets_one_address_with_its_port() {
        for (address, expected) in [
            ("100.64.0.2", "/v:100.64.0.2:3389"),
            ("fd7a:115c:a1e0::2", "/v:[fd7a:115c:a1e0::2]:3389"),
        ] {
            assert_eq!(computer(address.parse().unwrap()), expected);
        }
    }
}
