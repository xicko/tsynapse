use objc2_app_kit::{NSEvent, NSScreen, NSWindowButton, NSWindowStyleMask};
use objc2_foundation::{MainThreadMarker, NSPoint, NSRect};
use tauri::{
    AppHandle, LogicalPosition, LogicalSize, Manager, TitleBarStyle, Webview, WebviewWindow,
    WebviewWindowBuilder, Wry,
};
use tauri_nspanel::{CollectionBehavior, ManagerExt, PanelLevel, WebviewWindowExt};
use tokio::sync::oneshot;

use self::kind::ClipboardPanel;
use super::{
    LABEL,
    place::{Area, beside},
};
use crate::{error, tray};

mod kind {
    use tauri_nspanel::tauri_panel;

    tauri_panel! {
        panel!(ClipboardPanel {
            config: {
                can_become_key_window: true,
                is_floating_panel: true
            }
        })
    }
}

pub fn shape(
    builder: WebviewWindowBuilder<'_, Wry, AppHandle>,
) -> WebviewWindowBuilder<'_, Wry, AppHandle> {
    builder
        .decorations(true)
        .title_bar_style(TitleBarStyle::Overlay)
        .hidden_title(true)
        .focused(false)
}

pub async fn prepare(window: &WebviewWindow) -> error::Result<()> {
    on_the_main_thread(window, |window| {
        let panel = window.to_panel::<ClipboardPanel<Wry>>()?;
        panel
            .add_style_mask(NSWindowStyleMask::NonactivatingPanel)
            .map_err(std::io::Error::other)
            .map_err(tauri::Error::Io)?;
        panel.set_level(PanelLevel::Status.value());
        panel.set_hides_on_deactivate(false);
        panel.set_collection_behavior(
            CollectionBehavior::new()
                .move_to_active_space()
                .full_screen_auxiliary()
                .value(),
        );
        panel.as_panel().setCanHide(false);
        let buttons = [
            NSWindowButton::CloseButton,
            NSWindowButton::MiniaturizeButton,
            NSWindowButton::ZoomButton,
        ];
        for button in buttons {
            if let Some(button) = panel.as_panel().standardWindowButton(button) {
                button.setHidden(true);
            }
        }
        Ok(())
    })
    .await
}

pub async fn move_beside_the_icon(
    window: &WebviewWindow,
    size: LogicalSize<f64>,
) -> error::Result<()> {
    let icon = match tray::icon(window.app_handle()) {
        Some(icon) => icon.with_inner_tray_icon(|icon| {
            let main_thread = MainThreadMarker::new()?;
            let bar = icon.ns_status_item()?.button(main_thread)?.window()?;
            bar.screen().map(|_| middle_of(bar.frame()))
        })?,
        None => None,
    };
    on_the_main_thread(window, move |window| {
        if let Some((x, area)) = under_the_menu_bar(icon) {
            let (left, top) = beside((x, area.top), area, (size.width, size.height));
            window.set_position(LogicalPosition::new(left, top))?;
        }
        Ok(())
    })
    .await
}

pub async fn bring_forward(window: &WebviewWindow) -> error::Result<()> {
    on_the_main_thread(window, |window| {
        if let Ok(panel) = window.app_handle().get_webview_panel(LABEL) {
            panel.show_and_make_key();
            let page: &Webview = window.as_ref();
            page.set_focus()?;
        }
        Ok(())
    })
    .await
}

pub async fn let_go(window: &WebviewWindow) -> error::Result<()> {
    on_the_main_thread(window, |window| {
        if let Ok(panel) = window.app_handle().get_webview_panel(LABEL) {
            panel.to_window();
        }
        Ok(())
    })
    .await
}

async fn on_the_main_thread(
    window: &WebviewWindow,
    work: impl FnOnce(&WebviewWindow) -> tauri::Result<()> + Send + 'static,
) -> error::Result<()> {
    let (sender, done) = oneshot::channel();
    let owned = window.clone();
    window.run_on_main_thread(move || {
        let _ = sender.send(work(&owned));
    })?;
    match done.await {
        Ok(result) => Ok(result?),
        Err(_) => Err(tauri::Error::FailedToReceiveMessage.into()),
    }
}

fn under_the_menu_bar(icon: Option<NSPoint>) -> Option<(f64, Area)> {
    let main_thread = MainThreadMarker::new()?;
    let screens = NSScreen::screens(main_thread);
    let first = screens.firstObject()?.frame();
    let frames: Vec<_> = screens.iter().map(|screen| screen.frame()).collect();
    let point = on_a_screen(icon, &frames).unwrap_or_else(NSEvent::mouseLocation);
    let screen = screens
        .iter()
        .find(|screen| contains(screen.frame(), point))
        .or_else(|| NSScreen::mainScreen(main_thread))?;
    Some((point.x, area_from_the_top(screen.visibleFrame(), first)))
}

fn on_a_screen(icon: Option<NSPoint>, screens: &[NSRect]) -> Option<NSPoint> {
    icon.filter(|icon| screens.iter().any(|screen| contains(*screen, *icon)))
}

fn middle_of(NSRect { origin, size }: NSRect) -> NSPoint {
    NSPoint::new(origin.x + size.width / 2.0, origin.y + size.height / 2.0)
}

fn contains(NSRect { origin, size }: NSRect, NSPoint { x, y }: NSPoint) -> bool {
    (origin.x..=origin.x + size.width).contains(&x)
        && (origin.y..=origin.y + size.height).contains(&y)
}

fn area_from_the_top(NSRect { origin, size }: NSRect, first_screen: NSRect) -> Area {
    Area {
        left: origin.x,
        top: first_screen.size.height - origin.y - size.height,
        width: size.width,
        height: size.height,
    }
}

#[cfg(test)]
mod tests {
    use objc2_foundation::NSSize;

    use super::*;

    const FIRST: NSRect = NSRect::new(NSPoint::new(0.0, 0.0), NSSize::new(1440.0, 900.0));

    #[test]
    fn a_screen_is_measured_from_the_top_of_the_first_one() {
        let below_the_menu_bar = NSRect::new(NSPoint::new(0.0, 70.0), NSSize::new(1440.0, 805.0));
        assert_eq!(
            area_from_the_top(below_the_menu_bar, FIRST),
            Area {
                left: 0.0,
                top: 25.0,
                width: 1440.0,
                height: 805.0,
            }
        );
        let higher_one = NSRect::new(NSPoint::new(1440.0, 200.0), NSSize::new(1920.0, 1055.0));
        assert_eq!(area_from_the_top(higher_one, FIRST).top, -355.0);
    }

    #[test]
    fn an_icon_without_room_in_the_menu_bar_is_on_no_screen() {
        let in_the_bar = NSPoint::new(1200.0, 888.0);
        let pushed_out = NSPoint::new(-3896.0, 888.0);
        assert_eq!(on_a_screen(Some(in_the_bar), &[FIRST]), Some(in_the_bar));
        assert_eq!(on_a_screen(Some(pushed_out), &[FIRST]), None);
        assert_eq!(on_a_screen(None, &[FIRST]), None);
    }

    #[test]
    fn a_pointer_at_the_very_top_is_on_the_screen() {
        assert!(contains(FIRST, NSPoint::new(720.0, 900.0)));
        assert!(!contains(FIRST, NSPoint::new(1500.0, 450.0)));
    }
}
