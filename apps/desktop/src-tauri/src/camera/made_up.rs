use std::{thread::sleep, time::Duration};

use super::{
    picture::{Format, Picture},
    reader::Lens,
    talk::{Camera, End, List, Wish},
};
#[cfg(feature = "made-up-camera")]
use crate::words::Reason;

const MOVING: &str = "made-up";
const IN_USE: &str = "made-up-in-use";
const IN_USE_LATE: &str = "made-up-in-use-late";
const GREY: u8 = 128;
const DARKEST: u32 = 16;
const SHADES: u32 = 220;
const BETWEEN: Duration = Duration::from_millis(33);

#[cfg(feature = "made-up-camera")]
pub async fn ask() {}

#[cfg(feature = "made-up-camera")]
pub fn refusal() -> Option<Reason> {
    None
}

pub struct MadeUp {
    width: u32,
    height: u32,
    shift: u32,
    is_in_use: bool,
}

pub fn list() -> List {
    let camera = |id: &str, name: &str, is_phone| Camera {
        id: id.into(),
        name: name.into(),
        is_phone,
    };
    List {
        cameras: vec![
            camera(MOVING, "Made-up camera", false),
            camera(IN_USE, "Made-up phone in use", true),
            camera(IN_USE_LATE, "Made-up camera in use", false),
        ],
        lacks: None,
    }
}

impl Lens for MadeUp {
    fn open(wish: &Wish) -> Result<Self, End> {
        match wish.camera_id.as_str() {
            id @ (MOVING | IN_USE_LATE) => Ok(Self {
                width: wish.longest_side & !1,
                height: (wish.longest_side * 9 / 16) & !1,
                shift: 0,
                is_in_use: id == IN_USE_LATE,
            }),
            IN_USE => Err(End::InUse),
            _ => Err(End::Unplugged),
        }
    }

    fn look(&mut self) -> Result<Option<Picture>, End> {
        if self.is_in_use {
            return Err(End::InUse);
        }
        sleep(BETWEEN);
        self.shift += 4;
        let shift = self.shift;
        let data = (0..self.height)
            .flat_map(|y| (0..self.width).map(move |x| DARKEST + (x + y + shift) % SHADES))
            .flat_map(|light| [u8::try_from(light).unwrap_or(GREY), GREY])
            .collect();
        Ok(Picture::taken(Format::Yuyv, self.width, self.height, data))
    }
}
