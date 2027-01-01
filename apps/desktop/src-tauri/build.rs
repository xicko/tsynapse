use std::fs;

use tauri_build::{AppManifest, Attributes, try_build};

const RELEASE: &str = "binaries/release";

const COMMANDS: &[&str] = &[
    "watch",
    "listen",
    "find_hubs",
    "set_hub",
    "set_theme",
    "set_color",
    "set_size",
    "set_language",
    "set_node",
    "set_wake",
    "set_adb",
    "set_power",
    "set_terminal",
    "set_agent",
    "set_folders",
    "set_explorer",
    "set_mirror",
    "set_camera",
    "add_agent_folder",
    "remove_agent_folder",
    "set_receive",
    "open_receive_folder",
    "open_screen",
    "open_session",
    "set_start_at_login",
    "set_stay_awake",
    "set_tray",
    "set_notifications",
    "set_clipboard",
    "send_kept",
    "take_text",
    "take_picture",
    "take_files_to_send",
    "choose_files_to_send",
    "begin_copy",
    "add_to_copy",
    "deliver_file",
    "stop_delivery",
    "fetch_file",
    "forget_download",
    "tell_download",
    "read_file_to_send",
    "forget_files_to_send",
    "ignore_next_copy",
    "hide_panel",
    "open_from_panel",
    "set_panel_shortcut",
    "set_paste",
    "set_update_by_itself",
    "check_for_update",
    "install_update",
    "put_off_update",
];

fn main() {
    println!("cargo::rerun-if-changed={RELEASE}");
    let release = fs::read_to_string(RELEASE).unwrap_or_default();
    println!("cargo::rustc-env=TSYN_RELEASE={}", release.trim());
    let manifest = AppManifest::new().commands(COMMANDS);
    if let Err(error) = try_build(Attributes::new().app_manifest(manifest)) {
        eprintln!("{error:#}");
        std::process::exit(1);
    }
}
