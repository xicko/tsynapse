const GAP: f64 = 6.0;

pub type Point = (f64, f64);

#[derive(Clone, Copy, Debug, PartialEq)]
pub struct Area {
    pub left: f64,
    pub top: f64,
    pub width: f64,
    pub height: f64,
}

pub fn beside((x, y): Point, area: Area, (width, height): Point) -> Point {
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
