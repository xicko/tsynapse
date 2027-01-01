use crate::panel::place::Area;

const MOST: f64 = 0.75;

pub fn is_mostly_on(screens: &[Area], window: Area) -> bool {
    let seen: f64 = screens.iter().map(|screen| shared(*screen, window)).sum();
    seen > 0.0 && seen >= window.width * window.height * MOST
}

fn shared(one: Area, other: Area) -> f64 {
    let width = (one.left + one.width).min(other.left + other.width) - one.left.max(other.left);
    let height = (one.top + one.height).min(other.top + other.height) - one.top.max(other.top);
    width.max(0.0) * height.max(0.0)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn area(left: f64, top: f64, width: f64, height: f64) -> Area {
        Area {
            left,
            top,
            width,
            height,
        }
    }

    #[test]
    fn a_message_that_was_dragged_off_the_screen_is_not_seen() {
        let screens = [
            area(0.0, 0.0, 1920.0, 1080.0),
            area(-1280.0, 200.0, 1280.0, 720.0),
        ];
        let at = |left, top| is_mostly_on(&screens, area(left, top, 340.0, 124.0));
        assert!(at(1574.0, 6.0) && at(-1000.0, 300.0));
        assert!(at(-170.0, 300.0), "half on each of two screens");
        assert!(at(1650.0, 6.0), "a small part is outside");
        assert!(!at(1750.0, 6.0) && !at(100.0, 1020.0));
        assert!(!at(3000.0, 6.0) && !at(-1000.0, 10.0));
        assert!(!is_mostly_on(&[], area(0.0, 0.0, 340.0, 124.0)));
        assert!(!is_mostly_on(&screens, area(0.0, 0.0, 0.0, 0.0)));
    }
}
