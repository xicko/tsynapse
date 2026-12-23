use tauri::{AppHandle, async_runtime::spawn_blocking};
use tauri_plugin_notification::NotificationExt;

use crate::{error::Result, node::Message, text::shorten, window};

const LONGEST_TITLE: usize = 100;
const LONGEST_BODY: usize = 400;
const BODY_IS_MARKUP: bool = cfg!(all(unix, not(target_os = "macos")));

pub fn about(app: AppHandle) -> impl Fn(Message) + Send + Sync + 'static {
    move |message| {
        let app = app.clone();
        spawn_blocking(move || {
            if window::is_in_front(&app) {
                return;
            }
            if let Err(error) = show(&app, &message.title, &message.body) {
                log::error!("a message could not be shown: {error}");
            }
        });
    }
}

pub fn show(app: &AppHandle, title: &str, body: &str) -> Result<()> {
    app.notification()
        .builder()
        .title(one_line(title, LONGEST_TITLE))
        .body(body_text(body, BODY_IS_MARKUP))
        .show()?;
    Ok(())
}

fn body_text(text: &str, is_markup: bool) -> String {
    let text = one_line(text, LONGEST_BODY);
    if !is_markup {
        return text;
    }
    text.replace('&', "&amp;")
        .replace('<', "&lt;")
        .replace('>', "&gt;")
}

fn one_line(text: &str, longest: usize) -> String {
    let words = text.split_whitespace().collect::<Vec<_>>().join(" ");
    shorten(&words, longest)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_notification_is_short_and_on_one_line() {
        assert_eq!(one_line("  Two\n\nlines\t", 100), "Two lines");
        let long = one_line(&"ө".repeat(1000), LONGEST_BODY);
        assert_eq!(long.chars().count(), LONGEST_BODY);
        assert!(long.ends_with('…'));
    }

    #[test]
    fn a_message_cannot_bring_its_own_links_and_pictures() {
        let body = "a < b & <a href=\"https://example.com\">your bank</a>";
        assert_eq!(body_text(body, false), body);
        assert_eq!(
            body_text(body, true),
            "a &lt; b &amp; &lt;a href=\"https://example.com\"&gt;your bank&lt;/a&gt;"
        );
        let long = body_text(&"<".repeat(1000), true);
        assert!(long.starts_with("&lt;&lt;") && long.ends_with("&lt;…"));
    }
}
