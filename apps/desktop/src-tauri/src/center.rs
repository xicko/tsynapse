#![expect(
    deprecated,
    reason = "The new notification center of macOS wants an app that is signed by a known developer"
)]

use objc2_foundation::{NSString, NSUserNotificationCenter};

use crate::shown::Gone;

pub fn remove(gone: &Gone) {
    let title = NSString::from_str(&gone.card.title);
    let body = NSString::from_str(&gone.card.body);
    let center = NSUserNotificationCenter::defaultUserNotificationCenter();
    let mut alike: Vec<_> = center
        .deliveredNotifications()
        .iter()
        .filter(|one| {
            one.title().is_some_and(|text| text == title)
                && one.informativeText().is_some_and(|text| text == body)
        })
        .map(|one| {
            let delivered = one.actualDeliveryDate();
            (
                delivered.map_or(0.0, |date| date.timeIntervalSince1970()),
                one,
            )
        })
        .collect();
    alike.sort_by(|(one, _), (other, _)| other.total_cmp(one));
    if let Some((_, found)) = alike.get(gone.newer_alike) {
        center.removeDeliveredNotification(found);
    }
}
