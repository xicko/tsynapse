use tauri::{Monitor, WebviewWindow};

use crate::error::Result;

const NO_SCREEN: &str = "WinDisc";

pub async fn prepare(_: &WebviewWindow) -> Result<()> {
    Ok(())
}

pub async fn bring_forward(window: &WebviewWindow) -> Result<()> {
    window.show()?;
    Ok(())
}

pub async fn let_go(_: &WebviewWindow) -> Result<()> {
    Ok(())
}

pub fn is_in_front_of_somebody(window: &WebviewWindow) -> bool {
    let is_real = |monitor: Monitor| monitor.name().is_none_or(|name| name != NO_SCREEN);
    window.current_monitor().ok().flatten().is_some_and(is_real)
}
