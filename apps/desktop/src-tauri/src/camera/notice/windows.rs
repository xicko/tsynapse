use std::io;

use tauri::{Monitor, WebviewWindow};
use winsafe::{
    DwmAttr, EnumWindows, HWND, HwndPlace, POINT, RECT, SIZE,
    co::{DWMWA, GA, HWND_PLACE, SWP},
};

use super::seen::is_mostly_on;
use crate::{error::Result, panel::place::Area};

const NO_SCREEN: &str = "WinDisc";
const THE_DESKTOP: [&str; 2] = ["Progman", "WorkerW"];

pub async fn prepare(_: &WebviewWindow) -> Result<()> {
    Ok(())
}

pub async fn bring_forward(window: &WebviewWindow) -> Result<()> {
    let window = of_the_system(window).ok_or(tauri::Error::WindowNotFound)?;
    let as_it_is = SWP::NOMOVE | SWP::NOSIZE;
    window
        .SetWindowPos(
            HwndPlace::Place(HWND_PLACE::TOPMOST),
            POINT::default(),
            SIZE::default(),
            as_it_is | SWP::SHOWWINDOW | SWP::NOACTIVATE,
        )
        .map_err(|error| tauri::Error::from(io::Error::other(error.to_string())))?;
    Ok(())
}

pub async fn let_go(_: &WebviewWindow) -> Result<()> {
    Ok(())
}

pub fn is_in_front_of_somebody(window: &WebviewWindow) -> bool {
    let Some(system) = of_the_system(window) else {
        return false;
    };
    let Ok(place) = system.GetWindowRect() else {
        return false;
    };
    let screens: Vec<_> = window
        .available_monitors()
        .unwrap_or_default()
        .iter()
        .filter(|monitor| monitor.name().is_none_or(|name| name != NO_SCREEN))
        .map(area_of)
        .collect();
    is_on_this_desktop(&system)
        && is_mostly_on(&screens, area(place))
        && !is_under_the_desktop(place)
}

fn is_on_this_desktop(window: &HWND) -> bool {
    matches!(
        window.DwmGetWindowAttribute(DWMWA::CLOAKED),
        Ok(DwmAttr::Cloaked(by)) if by.raw() == 0
    )
}

fn is_under_the_desktop(place: RECT) -> bool {
    let middle = POINT {
        x: i32::midpoint(place.left, place.right),
        y: i32::midpoint(place.top, place.bottom),
    };
    HWND::WindowFromPoint(middle)
        .and_then(|window| window.GetAncestor(GA::ROOT))
        .and_then(|window| window.GetClassName().ok())
        .is_some_and(|class| THE_DESKTOP.contains(&class.as_str()))
}

fn of_the_system(window: &WebviewWindow) -> Option<HWND> {
    let wanted = window.hwnd().ok()?.0;
    let mut found = None;
    let _ = EnumWindows(|window| {
        let is_it = window.ptr() == wanted;
        if is_it {
            found = Some(window);
        }
        !is_it
    });
    found
}

fn area(place: RECT) -> Area {
    Area {
        left: place.left.into(),
        top: place.top.into(),
        width: (place.right - place.left).into(),
        height: (place.bottom - place.top).into(),
    }
}

fn area_of(monitor: &Monitor) -> Area {
    let (place, size) = (monitor.position(), monitor.size());
    Area {
        left: place.x.into(),
        top: place.y.into(),
        width: size.width.into(),
        height: size.height.into(),
    }
}
