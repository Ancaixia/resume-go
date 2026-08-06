package sample

import _ "embed"

// cjkFont is a glyph-subset of Microsoft YaHei (only the characters used by
// the sample resume/job description). Subsetting keeps it small (~65KB) while
// letting gofpdf embed a real Unicode font so Chinese renders and extracts
// correctly — the core fonts (Arial/Helvetica) are WinAnsi-only and mangle CJK.
//
// Regenerate with: python tools/subset_font.py
//
//go:embed fonts/msyh.subset.ttf
var cjkFontTTF []byte
