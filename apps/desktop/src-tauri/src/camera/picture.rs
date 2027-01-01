use super::talk::LARGEST;

const HEAD: usize = 16;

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

    fn lines(self, width: usize, height: usize) -> Option<(usize, usize)> {
        match self {
            Self::Mjpeg => None,
            Self::Yuyv => Some((width * 2, height)),
            Self::Nv12 => Some((width, height + height / 2)),
        }
    }

    pub fn fits(self, width: u32, height: u32) -> bool {
        let (width, height) = (width as usize, height as usize);
        self.lines(width, height).is_none_or(|(line, lines)| {
            width.is_multiple_of(2) && height.is_multiple_of(2) && HEAD + line * lines <= LARGEST
        })
    }
}

impl Picture {
    pub fn taken(format: Format, width: u32, height: u32, mut data: Vec<u8>) -> Option<Self> {
        if let Some((line, lines)) = format.lines(width as usize, height as usize) {
            let from_line_to_line = data.len().checked_div(lines)?;
            if from_line_to_line < line {
                return None;
            }
            if from_line_to_line > line {
                for number in 1..lines {
                    let start = number * from_line_to_line;
                    data.copy_within(start..start + line, number * line);
                }
            }
            data.truncate(line * lines);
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

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_picture_has_no_gaps_between_its_lines() {
        let taken = vec![1, 1, 1, 1, 0, 0, 2, 2, 2, 2, 0, 0, 9];
        let picture = Picture::taken(Format::Yuyv, 2, 2, taken).unwrap();
        assert_eq!(picture.data(), [1, 1, 1, 1, 2, 2, 2, 2]);

        let taken = vec![1, 1, 0, 2, 2, 0, 3, 3, 0];
        let picture = Picture::taken(Format::Nv12, 2, 2, taken).unwrap();
        assert_eq!(picture.data(), [1, 1, 2, 2, 3, 3]);

        let without_gaps = vec![7; 8];
        let picture = Picture::taken(Format::Yuyv, 2, 2, without_gaps.clone()).unwrap();
        assert_eq!(picture.data(), without_gaps);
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
