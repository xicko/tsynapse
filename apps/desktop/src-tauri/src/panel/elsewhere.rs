use tauri::{AppHandle, WebviewWindow, WebviewWindowBuilder, Wry};

use crate::error::Result;

pub fn shape(
    builder: WebviewWindowBuilder<'_, Wry, AppHandle>,
) -> WebviewWindowBuilder<'_, Wry, AppHandle> {
    builder
}

pub async fn prepare(_: &WebviewWindow) -> Result<()> {
    Ok(())
}

pub async fn bring_forward(window: &WebviewWindow) -> Result<()> {
    window.show()?;
    window.set_focus()?;
    Ok(())
}

pub async fn let_go(_: &WebviewWindow) -> Result<()> {
    Ok(())
}
