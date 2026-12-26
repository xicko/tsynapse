use tauri::{
    AppHandle, LogicalPosition, LogicalSize, Manager, Monitor, PhysicalPosition, WebviewWindow,
    WebviewWindowBuilder, Wry, tray::TrayIcon,
};

use super::place::{Area, beside};
use crate::{error::Result, tray};

pub fn shape(
    builder: WebviewWindowBuilder<'_, Wry, AppHandle>,
) -> WebviewWindowBuilder<'_, Wry, AppHandle> {
    builder
}

pub async fn prepare(_: &WebviewWindow) -> Result<()> {
    Ok(())
}

pub async fn move_beside_the_icon(window: &WebviewWindow, size: LogicalSize<f64>) -> Result<()> {
    let Some((anchor, monitor)) = anchor(window.app_handle())? else {
        return Ok(());
    };
    let scale = monitor.scale_factor();
    let area = monitor.work_area();
    let area = Area {
        left: f64::from(area.position.x) / scale,
        top: f64::from(area.position.y) / scale,
        width: f64::from(area.size.width) / scale,
        height: f64::from(area.size.height) / scale,
    };
    let anchor = (anchor.x / scale, anchor.y / scale);
    let (left, top) = beside(anchor, area, (size.width, size.height));
    window.set_position(LogicalPosition::new(left, top).to_physical::<f64>(scale))?;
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

fn anchor(app: &AppHandle) -> Result<Option<(PhysicalPosition<f64>, Monitor)>> {
    let anchor = match tray::icon(app) {
        Some(icon) => middle_of(&icon)?,
        None => None,
    };
    let anchor = match anchor {
        Some(middle) => middle,
        None => app.cursor_position()?,
    };
    let monitor = match app.monitor_from_point(anchor.x, anchor.y)? {
        Some(monitor) => Some(monitor),
        None => app.primary_monitor()?,
    };
    Ok(monitor.map(|monitor| (anchor, monitor)))
}

fn middle_of(icon: &TrayIcon) -> Result<Option<PhysicalPosition<f64>>> {
    Ok(icon.rect()?.map(|icon| {
        let corner = icon.position.to_physical::<f64>(1.0);
        let size = icon.size.to_physical::<f64>(1.0);
        PhysicalPosition::new(corner.x + size.width / 2.0, corner.y + size.height / 2.0)
    }))
}
