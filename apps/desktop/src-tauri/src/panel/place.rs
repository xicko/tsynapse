use tauri::{
    AppHandle, LogicalPosition, LogicalSize, Manager, Monitor, PhysicalPosition, Position,
    WebviewWindow,
};

use crate::{error::Result, tray};

const GAP: f64 = 6.0;

#[derive(Clone, Copy, Debug, PartialEq)]
struct Area {
    left: f64,
    top: f64,
    width: f64,
    height: f64,
}

type Point = (f64, f64);

pub fn move_beside_the_icon(window: &WebviewWindow, size: LogicalSize<f64>) -> Result<()> {
    let app = window.app_handle();
    let Some((anchor, monitor)) = anchor(app)? else {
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
    let (x, y) = beside(anchor, area, (size.width, size.height));
    let place = LogicalPosition::new(x, y);
    window.set_position(if cfg!(target_os = "macos") {
        Position::Logical(place)
    } else {
        Position::Physical(place.to_physical(scale))
    })?;
    Ok(())
}

fn anchor(app: &AppHandle) -> Result<Option<(PhysicalPosition<f64>, Monitor)>> {
    let anchor = match tray::middle_of_the_icon(app)? {
        Some(middle) => middle,
        None => app.cursor_position()?,
    };
    let monitor = match app.monitor_from_point(anchor.x, anchor.y)? {
        Some(monitor) => Some(monitor),
        None => app.primary_monitor()?,
    };
    Ok(monitor.map(|monitor| (anchor, monitor)))
}

fn beside((x, y): Point, area: Area, (width, height): Point) -> Point {
    let last = area.left + area.width - width - GAP;
    let left = (x - width / 2.0).min(last).max(area.left + GAP);
    let is_above = y < area.top + area.height / 2.0;
    let top = if is_above {
        area.top + GAP
    } else {
        area.top + area.height - height - GAP
    };
    (left, top.max(area.top))
}

#[cfg(test)]
mod tests {
    use super::*;

    const SIZE: Point = (380.0, 520.0);
    const SCREEN: Area = Area {
        left: 0.0,
        top: 25.0,
        width: 1440.0,
        height: 875.0,
    };

    #[test]
    fn it_hangs_under_an_icon_at_the_top() {
        assert_eq!(beside((1000.0, 12.0), SCREEN, SIZE), (810.0, 31.0));
    }

    #[test]
    fn it_stays_on_the_screen_beside_an_icon_in_a_corner() {
        assert_eq!(beside((1430.0, 12.0), SCREEN, SIZE), (1054.0, 31.0));
        assert_eq!(beside((4.0, 12.0), SCREEN, SIZE), (6.0, 31.0));
    }

    #[test]
    fn it_stands_on_a_bar_at_the_bottom_of_another_screen() {
        let second = Area {
            left: 1440.0,
            top: -200.0,
            width: 1920.0,
            height: 1040.0,
        };
        assert_eq!(beside((3200.0, 860.0), second, SIZE), (2974.0, 314.0));
    }

    #[test]
    fn a_small_screen_shows_its_top() {
        let small = Area {
            height: 400.0,
            ..SCREEN
        };
        assert_eq!(beside((700.0, 420.0), small, SIZE).1, 25.0);
    }
}
