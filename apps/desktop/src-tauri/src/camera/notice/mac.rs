use std::io;

use objc2::runtime::AnyObject;
use objc2_app_kit::NSWindowStyleMask;
use objc2_core_graphics::CGSessionCopyCurrentDictionary;
use objc2_foundation::{NSDictionary, NSNumber, NSString};
use tauri::{Manager, WebviewWindow, Wry};
use tauri_nspanel::{CollectionBehavior, ManagerExt, PanelLevel, WebviewWindowExt};

use self::kind::LookedAtPanel;
pub use crate::mac_window::let_go;
use crate::{
    error::Result,
    mac_window::{is_on_a_screen, on_the_main_thread},
};

const IN_FRONT: &str = "kCGSSessionOnConsoleKey";

mod kind {
    use tauri_nspanel::tauri_panel;

    tauri_panel! {
        panel!(LookedAtPanel {
            config: {
                can_become_key_window: true,
                is_floating_panel: true
            }
        })
    }
}

pub async fn prepare(window: &WebviewWindow) -> Result<()> {
    on_the_main_thread(window, |window| {
        let panel = window.to_panel::<LookedAtPanel<Wry>>()?;
        panel
            .add_style_mask(NSWindowStyleMask::NonactivatingPanel)
            .map_err(io::Error::other)?;
        panel.set_level(PanelLevel::Status.value());
        panel.set_hides_on_deactivate(false);
        panel.set_collection_behavior(
            CollectionBehavior::new()
                .can_join_all_spaces()
                .full_screen_auxiliary()
                .value(),
        );
        panel.as_panel().setCanHide(false);
        Ok(())
    })
    .await
}

pub async fn bring_forward(window: &WebviewWindow) -> Result<()> {
    on_the_main_thread(window, |window| {
        if let Ok(panel) = window.app_handle().get_webview_panel(window.label()) {
            panel.order_front_regardless();
        }
        Ok(())
    })
    .await
}

pub fn is_in_front_of_somebody(window: &WebviewWindow) -> bool {
    is_account_in_front().unwrap_or_default() && is_on_a_screen(window)
}

fn is_account_in_front() -> Option<bool> {
    let session = CGSessionCopyCurrentDictionary()?;
    let session: &AnyObject = (**session).as_ref();
    let session = session.downcast_ref::<NSDictionary>()?;
    let answer = session.objectForKey(&NSString::from_str(IN_FRONT))?;
    Some(answer.downcast::<NSNumber>().ok()?.as_bool())
}
