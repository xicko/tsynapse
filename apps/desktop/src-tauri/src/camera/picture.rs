use std::iter;

use super::talk::LARGEST;

const HEAD: usize = 16;
const STEP: usize = 16;
const FILLED_UP_TO: [usize; 3] = [STEP, 32, 64];

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Format {
    Mjpeg,
    Yuyv,
    Nv12,
}

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Picture {
    format: Format,
    width: u32,
    height: u32,
    data: Vec<u8>,
}

impl Format {
    fn letters(self) -> &'static [u8; 4] {
        match self {
            Self::Mjpeg => b"MJPG",
            Self::Yuyv => b"YUYV",
            Self::Nv12 => b"NV12",
        }
    }

    fn bytes_of_a_line(self, width: usize) -> Option<usize> {
        match self {
            Self::Mjpeg => None,
            Self::Yuyv => Some(width * 2),
            Self::Nv12 => Some(width),
        }
    }

    fn lines(self, height: usize) -> usize {
        match self {
            Self::Mjpeg => 0,
            Self::Yuyv => height,
            Self::Nv12 => height + height / 2,
        }
    }

    pub fn fits(self, width: u32, height: u32) -> bool {
        let (width, height) = (width as usize, height as usize);
        self.bytes_of_a_line(width).is_none_or(|line| {
            let size = HEAD + line * self.lines(height);
            width.is_multiple_of(2) && height.is_multiple_of(2) && size <= LARGEST
        })
    }
}

impl Picture {
    pub fn taken(format: Format, width: u32, height: u32, mut data: Vec<u8>) -> Option<Self> {
        if let Some(line) = format.bytes_of_a_line(width as usize) {
            let height = height as usize;
            let (from_line_to_line, rows) = layout(format, line, height, data.len())?;
            let moved = if (from_line_to_line, rows) == (line, height) {
                0
            } else {
                format.lines(height)
            };
            for number in 0..moved {
                let row = if number < height {
                    number
                } else {
                    number - height + rows
                };
                let start = row * from_line_to_line;
                data.copy_within(start..start + line, number * line);
            }
            data.truncate(line * format.lines(height));
        }
        let is_sent = !data.is_empty() && HEAD + data.len() <= LARGEST;
        is_sent.then_some(Self {
            format,
            width,
            height,
            data,
        })
    }

    pub fn head(&self, number: u32) -> [u8; HEAD] {
        let mut head = [0; HEAD];
        head[..4].copy_from_slice(self.format.letters());
        head[4..8].copy_from_slice(&number.to_be_bytes());
        head[8..12].copy_from_slice(&self.width.to_be_bytes());
        head[12..].copy_from_slice(&self.height.to_be_bytes());
        head
    }

    pub fn data(&self) -> &[u8] {
        &self.data
    }
}

fn layout(format: Format, line: usize, height: usize, size: usize) -> Option<(usize, usize)> {
    let lines = format.lines(height);
    if lines == 0 || size < line * lines {
        return None;
    }
    let is_usual = |step: usize| step == line || (step > line && step.is_multiple_of(STEP));
    let exact = iter::once(height)
        .chain(FILLED_UP_TO.map(|multiple| height.next_multiple_of(multiple)))
        .filter(|rows| size.is_multiple_of(format.lines(*rows)))
        .map(|rows| (size / format.lines(rows), rows))
        .filter(|(step, _)| is_usual(*step))
        .min_by_key(|(step, rows)| (*rows > height.next_multiple_of(STEP), *step));
    exact.or_else(|| {
        let step = size / lines;
        Some((if is_usual(step) { step } else { line }, height))
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    fn comes_out_straight(format: Format, size: (u32, u32), step: usize, rows: usize) -> bool {
        let (width, height) = (size.0 as usize, size.1 as usize);
        let line = format.bytes_of_a_line(width).unwrap();
        let mut data = vec![0; step * format.lines(rows)];
        let mut wanted = Vec::new();
        let colours = rows..rows + format.lines(height) - height;
        for (row, shade) in (0..height).chain(colours).zip((1..=251).cycle()) {
            data[row * step..][..line].fill(shade);
            wanted.extend(vec![shade; line]);
        }
        Picture::taken(format, size.0, size.1, data).unwrap().data() == wanted
    }

    #[test]
    fn a_picture_has_no_gaps_between_its_lines() {
        assert!(comes_out_straight(Format::Yuyv, (1920, 1080), 3840, 1080));
        assert!(comes_out_straight(Format::Nv12, (1920, 1080), 1920, 1080));
        assert!(comes_out_straight(Format::Yuyv, (1552, 1552), 3136, 1552));
        assert!(comes_out_straight(Format::Nv12, (1000, 720), 1024, 720));
    }

    #[test]
    fn a_picture_with_lines_below_it_does_not_come_out_slanted() {
        assert!(comes_out_straight(Format::Nv12, (1920, 1080), 1920, 1088));
        assert!(comes_out_straight(Format::Yuyv, (1920, 1080), 3840, 1088));
        assert!(comes_out_straight(Format::Nv12, (640, 360), 640, 384));
        assert!(comes_out_straight(Format::Nv12, (1000, 1080), 1024, 1088));
    }

    #[test]
    fn bytes_behind_a_picture_are_left_out() {
        for line in [1280, 1344] {
            let mut data = [vec![5; 1280], vec![0; line - 1280]].concat().repeat(360);
            data.extend([9; 100]);
            let picture = Picture::taken(Format::Yuyv, 640, 360, data).unwrap();
            assert_eq!(picture.data(), vec![5; 1280 * 360]);
        }
    }

    #[test]
    fn a_picture_that_is_too_small_or_too_large_is_left_out() {
        assert_eq!(Picture::taken(Format::Yuyv, 2, 2, vec![0; 7]), None);
        assert_eq!(Picture::taken(Format::Yuyv, 0, 0, vec![0; 7]), None);
        assert_eq!(Picture::taken(Format::Mjpeg, 2, 2, Vec::new()), None);
        assert_eq!(Picture::taken(Format::Mjpeg, 2, 2, vec![0; LARGEST]), None);
        assert!(Format::Yuyv.fits(1920, 1080) && Format::Yuyv.fits(3840, 2160));
        assert!(!Format::Yuyv.fits(4096, 2304));
    }

    #[test]
    fn the_head_of_a_picture_is_what_the_node_reads() {
        let picture = Picture::taken(Format::Mjpeg, 640, 360, vec![1]).unwrap();
        assert_eq!(
            picture.head(7),
            *b"MJPG\x00\x00\x00\x07\x00\x00\x02\x80\x00\x00\x01\x68"
        );
    }
}
