pub fn shorten(text: &str, longest: usize) -> String {
    if text.chars().count() <= longest {
        return text.to_owned();
    }
    let mut short: String = text.chars().take(longest.saturating_sub(1)).collect();
    short.push('…');
    short
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn long_text_is_cut_between_characters() {
        assert_eq!(shorten("өдөр", 4), "өдөр");
        assert_eq!(shorten("өдрийн", 4), "өдр…");
        assert_eq!(shorten("", 0), "");
    }
}
